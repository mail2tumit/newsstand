package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

func (h *Handler) loadOwnedComment(c *gin.Context, id int64) (db.GetCommentByIDRow, int64, bool) {
	userID, ok := h.requireUser(c)
	if !ok {
		return db.GetCommentByIDRow{}, 0, false
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	row, err := h.db.GetCommentByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "no comment with that ID")
		return row, userID, false
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read comment")
		return row, userID, false
	}
	if row.AuthorID != userID {
		writeError(c, http.StatusForbidden, "forbidden", "you can only change your own comments")
		return row, userID, false
	}
	return row, userID, true
}

// UpdateComment edits the viewer's own comment (PATCH /api/v1/comments/{id}).
func (h *Handler) UpdateComment(c *gin.Context, id int64) {
	_, userID, ok := h.loadOwnedComment(c, id)
	if !ok {
		return
	}
	var req api.UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a JSON body with text")
		return
	}
	body, ok := validateCommentBody(c, req.Body)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.db.UpdateCommentBody(ctx, db.UpdateCommentBodyParams{Body: body, ID: id}); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not edit your comment")
		return
	}
	row, err := h.db.GetCommentByID(ctx, id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read your comment")
		return
	}
	c.JSON(http.StatusOK, getCommentView(row).toAPI(userID, true, nil))
}

// DeleteComment deletes the viewer's own comment (DELETE /api/v1/comments/{id}).
func (h *Handler) DeleteComment(c *gin.Context, id int64) {
	if _, _, ok := h.loadOwnedComment(c, id); !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.db.DeleteComment(ctx, id); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not delete your comment")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) bindReactionToken(c *gin.Context) (*string, bool) {
	if c.Request.ContentLength == 0 {
		return nil, true
	}
	var req api.ReactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, true
	}
	return req.TurnstileToken, true
}

func (h *Handler) reactionState(c *gin.Context, target commentTarget, userID int64) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	count, err := h.db.CountReactions(ctx, target.countParams())
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read reactions")
		return
	}
	upvoted, err := h.db.ViewerUpvoted(ctx, target.viewerParams(userID))
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read reactions")
		return
	}
	c.JSON(http.StatusOK, api.ReactionState{Count: count, Upvoted: upvoted})
}

func (h *Handler) setReaction(c *gin.Context, target commentTarget, set bool) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	// Only setting an upvote is Turnstile-gated; withdrawing is a delete,
	// which ticket 04 leaves ungated. Both directions stay rate-limited.
	if set {
		token, _ := h.bindReactionToken(c)
		if !h.gateWrite(c, h.reactionLimiter, token) {
			return
		}
	} else if !h.gateRateLimit(c, h.reactionLimiter) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := target.applyReaction(ctx, h.db, userID, set); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not save your reaction")
		return
	}
	h.reactionState(c, target, userID)
}

// UpsertArticleReaction sets the viewer's upvote (PUT /api/v1/articles/{slug}/reaction).
func (h *Handler) UpsertArticleReaction(c *gin.Context, slug string) {
	if _, ok := h.requireUser(c); !ok {
		return
	}
	id, ok := h.resolveArticle(c, slug)
	if !ok {
		return
	}
	h.setReaction(c, articleTarget(id), true)
}

// WithdrawArticleReaction removes it (DELETE /api/v1/articles/{slug}/reaction).
func (h *Handler) WithdrawArticleReaction(c *gin.Context, slug string) {
	if _, ok := h.requireUser(c); !ok {
		return
	}
	id, ok := h.resolveArticle(c, slug)
	if !ok {
		return
	}
	h.setReaction(c, articleTarget(id), false)
}

// UpsertMatchReaction sets the viewer's upvote (PUT /api/v1/matches/{id}/reaction).
func (h *Handler) UpsertMatchReaction(c *gin.Context, id int64) {
	if _, ok := h.requireUser(c); !ok {
		return
	}
	mid, ok := h.resolveMatch(c, id)
	if !ok {
		return
	}
	h.setReaction(c, matchTarget(mid), true)
}

// WithdrawMatchReaction removes it (DELETE /api/v1/matches/{id}/reaction).
func (h *Handler) WithdrawMatchReaction(c *gin.Context, id int64) {
	if _, ok := h.requireUser(c); !ok {
		return
	}
	mid, ok := h.resolveMatch(c, id)
	if !ok {
		return
	}
	h.setReaction(c, matchTarget(mid), false)
}
