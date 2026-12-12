package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/auth"
	"github.com/tumit/newsstand/apps/api/internal/db"
	"github.com/tumit/newsstand/apps/api/internal/ratelimit"
)

// commentTarget names the community surface a comment or reaction attaches
// to: exactly one Article or one match. The kind+id tag replaces a pair of
// nullable IDs, so call sites never juggle which side is valid — the
// article-vs-match choice lives in the methods below.
type commentTarget struct {
	kind targetKind
	id   int64
}

type targetKind int

const (
	targetArticle targetKind = iota
	targetMatch
)

func articleTarget(id int64) commentTarget { return commentTarget{kind: targetArticle, id: id} }

func matchTarget(id int64) commentTarget { return commentTarget{kind: targetMatch, id: id} }

// articleID/matchID expose the target in the shape the sqlc queries take:
// the chosen side valid, the other invalid.
func (t commentTarget) articleID() pgtype.Int8 {
	if t.kind == targetArticle {
		return pgInt8(t.id)
	}
	return pgtype.Int8{}
}

func (t commentTarget) matchID() pgtype.Int8 {
	if t.kind == targetMatch {
		return pgInt8(t.id)
	}
	return pgtype.Int8{}
}

func (t commentTarget) listParams(limit, offset int32) db.ListTopLevelCommentsParams {
	return db.ListTopLevelCommentsParams{
		ArticleID:  t.articleID(),
		MatchID:    t.matchID(),
		PageLimit:  limit,
		PageOffset: offset,
	}
}

func (t commentTarget) countParams() db.CountReactionsParams {
	return db.CountReactionsParams{ArticleID: t.articleID(), MatchID: t.matchID()}
}

func (t commentTarget) viewerParams(userID int64) db.ViewerUpvotedParams {
	return db.ViewerUpvotedParams{UserID: userID, ArticleID: t.articleID(), MatchID: t.matchID()}
}

func (t commentTarget) createParams(authorID int64, parentID pgtype.Int8, body string) db.CreateCommentParams {
	return db.CreateCommentParams{
		AuthorID:  authorID,
		ArticleID: t.articleID(),
		MatchID:   t.matchID(),
		ParentID:  parentID,
		Body:      body,
	}
}

// matchesComment reports whether row sits on this target (used to reject a
// reply whose parent lives on a different target).
func (t commentTarget) matchesComment(row db.GetCommentByIDRow) bool {
	switch t.kind {
	case targetArticle:
		return row.ArticleID.Valid && row.ArticleID.Int64 == t.id
	default:
		return row.MatchID.Valid && row.MatchID.Int64 == t.id
	}
}

// applyReaction sets (set=true) or withdraws (set=false) userID's upvote on
// this target. The article-vs-match choice is encapsulated here so handlers
// never branch on the target kind.
func (t commentTarget) applyReaction(ctx context.Context, store CommunityStore, userID int64, set bool) error {
	switch t.kind {
	case targetArticle:
		if set {
			return store.UpsertArticleReaction(ctx, db.UpsertArticleReactionParams{UserID: userID, ArticleID: t.articleID()})
		}
		return store.DeleteArticleReaction(ctx, db.DeleteArticleReactionParams{UserID: userID, ArticleID: t.articleID()})
	default:
		if set {
			return store.UpsertMatchReaction(ctx, db.UpsertMatchReactionParams{UserID: userID, MatchID: t.matchID()})
		}
		return store.DeleteMatchReaction(ctx, db.DeleteMatchReactionParams{UserID: userID, MatchID: t.matchID()})
	}
}

func (h *Handler) resolveArticle(c *gin.Context, slug string) (int64, bool) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	row, err := h.db.GetArticleBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "no article with that slug")
		return 0, false
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read article")
		return 0, false
	}
	return row.ID, true
}

func (h *Handler) resolveMatch(c *gin.Context, id int64) (int64, bool) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := h.db.GetMatchByID(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(c, http.StatusNotFound, "not_found", "no match with that ID")
		} else {
			writeError(c, http.StatusInternalServerError, "internal_error", "could not read match")
		}
		return 0, false
	}
	return id, true
}

// gateRateLimit applies the per-IP limiter before a write settles.
func (h *Handler) gateRateLimit(c *gin.Context, limiter *ratelimit.Limiter) bool {
	if limiter != nil && !limiter.Allow(c.ClientIP()) {
		c.Header("Retry-After", "60")
		writeError(c, http.StatusTooManyRequests, "rate_limited", "too many writes from this network; try again in a minute")
		return false
	}
	return true
}

// gateTurnstile verifies the bot-defense token when a verifier is
// configured; a nil verifier (local development) skips the check.
func (h *Handler) gateTurnstile(c *gin.Context, token *string) bool {
	if h.turnstile != nil {
		tok := ""
		if token != nil {
			tok = *token
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		err := h.turnstile.Verify(ctx, tok)
		if errors.Is(err, auth.ErrTurnstileUnavailable) {
			writeError(c, http.StatusBadGateway, "turnstile_unavailable", "bot verification is unavailable; please retry")
			return false
		}
		if err != nil {
			writeError(c, http.StatusForbidden, "turnstile_failed", "bot verification failed")
			return false
		}
	}
	return true
}

// gateWrite applies the per-IP rate limit, then Turnstile, before a write
// settles. Either failing writes nothing. Creation/set writes use this;
// deletes — which ticket 04 does not Turnstile-gate — call gateRateLimit
// alone and stay rate-limited.
func (h *Handler) gateWrite(c *gin.Context, limiter *ratelimit.Limiter, token *string) bool {
	return h.gateRateLimit(c, limiter) && h.gateTurnstile(c, token)
}

func validateCommentBody(c *gin.Context, body string) (string, bool) {
	trimmed := strings.TrimSpace(body)
	if n := utf8.RuneCountInString(trimmed); n < 1 || n > 2000 {
		writeError(c, http.StatusBadRequest, "invalid_body", "comment must be between 1 and 2000 characters")
		return "", false
	}
	return trimmed, true
}

type commentView struct {
	id        int64
	body      string
	parentID  pgtype.Int8
	editedAt  pgtype.Timestamptz
	createdAt pgtype.Timestamptz
	authorID  int64
	author    api.CommentAuthor
}

func (v commentView) toAPI(viewerID int64, viewerKnown bool, replies []api.CommunityComment) api.CommunityComment {
	if replies == nil {
		replies = []api.CommunityComment{}
	}
	out := api.CommunityComment{
		Id:        v.id,
		Body:      v.body,
		Author:    v.author,
		CreatedAt: v.createdAt.Time.UTC(),
		Mine:      viewerKnown && v.authorID == viewerID,
		Replies:   replies,
	}
	if v.parentID.Valid {
		pid := v.parentID.Int64
		out.ParentId = &pid
	}
	if v.editedAt.Valid {
		t := v.editedAt.Time.UTC()
		out.EditedAt = &t
	}
	return out
}

func pgInt8(v int64) pgtype.Int8 { return pgtype.Int8{Int64: v, Valid: true} }

func authorView(id int64, name string, avatar pgtype.Text, favID pgtype.Int8, favName, favShort, favCrest, favColours pgtype.Text) api.CommentAuthor {
	author := api.CommentAuthor{Id: id, Name: name, AvatarUrl: optionalString(avatar)}
	if favID.Valid {
		team := apiTeam(favID.Int64, favName.String, favShort, favCrest, favColours)
		author.FavoriteTeam = &team
	}
	return author
}
