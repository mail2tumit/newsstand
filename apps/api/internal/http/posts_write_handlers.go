package httpapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/db"
	"github.com/tumit/newsstand/apps/api/internal/posts"
)

const (
	postSlugAttempts = 3
	maxURLChars      = 2048
)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// validateOptionalPostURL trims an optional URL field. An absent or blank
// value is stored as NULL; a present one must be an absolute http(s) URL
// within the length cap.
func validateOptionalPostURL(raw *string) (pgtype.Text, bool) {
	if raw == nil {
		return pgtype.Text{}, true
	}
	value := strings.TrimSpace(*raw)
	if value == "" {
		return pgtype.Text{}, true
	}
	if utf8.RuneCountInString(value) > maxURLChars || !posts.IsHTTPURL(value) {
		return pgtype.Text{}, false
	}
	return pgtype.Text{String: value, Valid: true}, true
}

// CreatePost publishes a post (POST /api/v1/posts). The handler is a thin
// shell: it gates the write, delegates the rules to internal/posts, and only
// then touches the store.
func (h *Handler) CreatePost(c *gin.Context) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}

	var req api.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a JSON body with title and body")
		return
	}

	title := strings.TrimSpace(req.Title)
	if n := utf8.RuneCountInString(title); n < 1 || n > posts.MaxTitleChars {
		writeError(c, http.StatusBadRequest, "invalid_title", fmt.Sprintf("title must be between 1 and %d characters", posts.MaxTitleChars))
		return
	}

	body := strings.TrimSpace(req.Body)
	if body == "" {
		writeError(c, http.StatusBadRequest, "invalid_body", "post body must not be empty")
		return
	}
	if utf8.RuneCountInString(body) > posts.MaxBodyChars {
		writeError(c, http.StatusBadRequest, "invalid_body", fmt.Sprintf("post body must be at most %d characters", posts.MaxBodyChars))
		return
	}
	if words := posts.WordCount(body); words > posts.MaxWords {
		writeError(c, http.StatusBadRequest, "post_too_long", fmt.Sprintf("post must be at most %d words (yours has %d)", posts.MaxWords, words))
		return
	}

	referenceURL, valid := validateOptionalPostURL(req.ReferenceUrl)
	if !valid {
		writeError(c, http.StatusBadRequest, "invalid_reference_url", "reference link must be a full http or https URL")
		return
	}
	imageURL, valid := validateOptionalPostURL(req.ImageUrl)
	if !valid {
		writeError(c, http.StatusBadRequest, "invalid_image_url", "cover image link must be a full http or https URL")
		return
	}
	if verr := posts.ValidateBBCode(body); verr != nil {
		writeError(c, http.StatusBadRequest, string(verr.Code), verr.Message)
		return
	}

	if !h.gateWrite(c, h.postLimiter, req.TurnstileToken) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	base := posts.Slugify(title)
	var id int64
	created := false
	for attempt := 0; attempt < postSlugAttempts; attempt++ {
		suffix, suffixErr := posts.RandomSuffix(rand.Reader)
		if suffixErr != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", "could not create your post")
			return
		}
		slug := posts.SlugWithSuffix(base, suffix)
		var err error
		id, err = h.db.CreatePost(ctx, db.CreatePostParams{
			AuthorID:     userID,
			Slug:         slug,
			Title:        title,
			Body:         body,
			ReferenceUrl: referenceURL,
			ImageUrl:     imageURL,
		})
		if err == nil {
			created = true
			break
		}
		if !isUniqueViolation(err) {
			writeError(c, http.StatusInternalServerError, "internal_error", "could not create your post")
			return
		}
	}
	if !created {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not create your post")
		return
	}

	row, err := h.db.GetPostByID(ctx, id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read your post")
		return
	}
	c.JSON(http.StatusCreated, postRecordFromIDRow(row).toAPI())
}

// DeletePost removes the viewer's own post (DELETE /api/v1/posts/{id}).
// Deletes are rate-limited but not Turnstile-gated, matching comment deletion.
func (h *Handler) DeletePost(c *gin.Context, id int64) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	if !h.gateRateLimit(c, h.postLimiter) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	row, err := h.db.GetPostByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "no post with that ID")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read post")
		return
	}
	if row.AuthorID != userID {
		writeError(c, http.StatusForbidden, "forbidden", "you can only delete your own posts")
		return
	}
	if err := h.db.DeletePost(ctx, id); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not delete your post")
		return
	}
	c.Status(http.StatusNoContent)
}
