package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

func (h *Handler) threadFor(c *gin.Context, target commentTarget, limit, offset *int) {
	page, err := parsePaging(limit, offset)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_paging", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.ListTopLevelComments(ctx, db.ListTopLevelCommentsParams{
		ArticleID:  target.articleID,
		MatchID:    target.matchID,
		PageLimit:  int32(page.limit + 1),
		PageOffset: int32(page.offset),
	})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read comments")
		return
	}
	hasMore := len(rows) > page.limit
	if hasMore {
		rows = rows[:page.limit]
	}

	parentIDs := make([]int64, 0, len(rows))
	views := make([]commentView, 0, len(rows))
	for _, row := range rows {
		parentIDs = append(parentIDs, row.ID)
		views = append(views, commentView{
			id: row.ID, body: row.Body, parentID: row.ParentID,
			editedAt: row.EditedAt, createdAt: row.CreatedAt, authorID: row.AuthorID,
			author: authorView(row.AuthorID, row.AuthorName, row.AuthorAvatarUrl, row.FavoriteTeamID, row.FavoriteTeamName, row.FavoriteTeamShortName, row.FavoriteTeamCrestUrl, row.FavoriteTeamColours),
		})
	}

	repliesByParent := map[int64][]commentView{}
	if len(parentIDs) > 0 {
		replies, err := h.db.ListReplies(ctx, parentIDs)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", "could not read comments")
			return
		}
		for _, row := range replies {
			pid := row.ParentID.Int64
			repliesByParent[pid] = append(repliesByParent[pid], commentView{
				id: row.ID, body: row.Body, parentID: row.ParentID,
				editedAt: row.EditedAt, createdAt: row.CreatedAt, authorID: row.AuthorID,
				author: authorView(row.AuthorID, row.AuthorName, row.AuthorAvatarUrl, row.FavoriteTeamID, row.FavoriteTeamName, row.FavoriteTeamShortName, row.FavoriteTeamCrestUrl, row.FavoriteTeamColours),
			})
		}
	}

	viewerID, viewerKnown := h.viewerID(c)
	comments := make([]api.CommunityComment, 0, len(views))
	for _, v := range views {
		replies := make([]api.CommunityComment, 0, len(repliesByParent[v.id]))
		for _, r := range repliesByParent[v.id] {
			replies = append(replies, r.toAPI(viewerID, viewerKnown, nil))
		}
		comments = append(comments, v.toAPI(viewerID, viewerKnown, replies))
	}

	count, err := h.db.CountReactions(ctx, db.CountReactionsParams{ArticleID: target.articleID, MatchID: target.matchID})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read reactions")
		return
	}
	upvoted := false
	if viewerKnown {
		upvoted, err = h.db.ViewerUpvoted(ctx, db.ViewerUpvotedParams{UserID: viewerID, ArticleID: target.articleID, MatchID: target.matchID})
		if err != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", "could not read reactions")
			return
		}
	}

	resp := api.CommentThreadResponse{
		Comments:      comments,
		HasMore:       hasMore,
		ReactionCount: count,
		ViewerUpvoted: upvoted,
	}
	if hasMore {
		next := page.offset + page.limit
		resp.NextOffset = &next
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) createComment(c *gin.Context, target commentTarget) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	var req api.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a JSON body with text")
		return
	}
	body, ok := validateCommentBody(c, req.Body)
	if !ok {
		return
	}
	if !h.gateWrite(c, h.commentLimiter, req.TurnstileToken) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	parent := pgtype.Int8{}
	if req.ParentId != nil {
		prow, err := h.db.GetCommentByID(ctx, *req.ParentId)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(c, http.StatusNotFound, "not_found", "no parent comment with that ID")
			return
		}
		if err != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", "could not read comments")
			return
		}
		sameTarget := (target.articleID.Valid && prow.ArticleID.Valid && prow.ArticleID.Int64 == target.articleID.Int64) ||
			(target.matchID.Valid && prow.MatchID.Valid && prow.MatchID.Int64 == target.matchID.Int64)
		if prow.ParentID.Valid || !sameTarget {
			writeError(c, http.StatusBadRequest, "invalid_parent", "replies must attach to a top-level comment on the same target")
			return
		}
		parent = pgtype.Int8{Int64: *req.ParentId, Valid: true}
	}

	id, err := h.db.CreateComment(ctx, db.CreateCommentParams{
		AuthorID:  userID,
		ArticleID: target.articleID,
		MatchID:   target.matchID,
		ParentID:  parent,
		Body:      body,
	})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not post your comment")
		return
	}
	row, err := h.db.GetCommentByID(ctx, id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read your comment")
		return
	}
	c.JSON(http.StatusCreated, getCommentView(row).toAPI(userID, true, nil))
}

func getCommentView(row db.GetCommentByIDRow) commentView {
	return commentView{
		id: row.ID, body: row.Body, parentID: row.ParentID,
		editedAt: row.EditedAt, createdAt: row.CreatedAt, authorID: row.AuthorID,
		author: authorView(row.AuthorID, row.AuthorName, row.AuthorAvatarUrl, row.FavoriteTeamID, row.FavoriteTeamName, row.FavoriteTeamShortName, row.FavoriteTeamCrestUrl, row.FavoriteTeamColours),
	}
}

// ListArticleComments reads an Article's thread (GET /api/v1/articles/{slug}/comments).
func (h *Handler) ListArticleComments(c *gin.Context, slug string, params api.ListArticleCommentsParams) {
	articleID, ok := h.resolveArticle(c, slug)
	if !ok {
		return
	}
	h.threadFor(c, commentTarget{articleID: pgtype.Int8{Int64: articleID, Valid: true}}, params.Limit, params.Offset)
}

// CreateArticleComment posts on an Article (POST /api/v1/articles/{slug}/comments).
func (h *Handler) CreateArticleComment(c *gin.Context, slug string) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	_ = userID
	articleID, ok := h.resolveArticle(c, slug)
	if !ok {
		return
	}
	h.createComment(c, commentTarget{articleID: pgtype.Int8{Int64: articleID, Valid: true}})
}

// ListMatchComments reads a match's thread (GET /api/v1/matches/{id}/comments).
func (h *Handler) ListMatchComments(c *gin.Context, id int64, params api.ListMatchCommentsParams) {
	matchID, ok := h.resolveMatch(c, id)
	if !ok {
		return
	}
	h.threadFor(c, commentTarget{matchID: pgtype.Int8{Int64: matchID, Valid: true}}, params.Limit, params.Offset)
}

// CreateMatchComment posts on a match (POST /api/v1/matches/{id}/comments).
func (h *Handler) CreateMatchComment(c *gin.Context, id int64) {
	if _, ok := h.requireUser(c); !ok {
		return
	}
	matchID, ok := h.resolveMatch(c, id)
	if !ok {
		return
	}
	h.createComment(c, commentTarget{matchID: pgtype.Int8{Int64: matchID, Valid: true}})
}
