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
	"github.com/tumit/newsstand/apps/api/internal/ratelimit"
)

type commentTarget struct {
	articleID pgtype.Int8
	matchID   pgtype.Int8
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

// gateWrite applies the per-IP rate limit, then Turnstile, before a write
// settles. Either failing writes nothing.
func (h *Handler) gateWrite(c *gin.Context, limiter *ratelimit.Limiter, token *string) bool {
	if limiter != nil && !limiter.Allow(c.ClientIP()) {
		c.Header("Retry-After", "60")
		writeError(c, http.StatusTooManyRequests, "rate_limited", "too many writes from this network; try again in a minute")
		return false
	}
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
