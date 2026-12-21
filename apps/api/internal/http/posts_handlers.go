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
	"github.com/tumit/newsstand/apps/api/internal/posts"
)

const maxPostPageSize = 50

// parsePostPaging applies the shared paging bounds and caps posts at 50 per
// page, the tighter limit the Community list contract advertises.
func parsePostPaging(limit, offset *int) (paging, error) {
	page, err := parsePaging(limit, offset)
	if err != nil {
		return page, err
	}
	if page.limit > maxPostPageSize {
		page.limit = maxPostPageSize
	}
	return page, nil
}

// postRecord is the shape every post row is flattened into before mapping to
// the API type, so the list and detail handlers share one conversion.
type postRecord struct {
	id               int64
	slug             string
	title            string
	body             string
	referenceURL     pgtype.Text
	imageURL         pgtype.Text
	createdAt        pgtype.Timestamptz
	authorID         int64
	authorName       string
	authorAvatar     pgtype.Text
	authorAvatarSeed pgtype.Text
	favID            pgtype.Int8
	favName          pgtype.Text
	favShort         pgtype.Text
	favCrest         pgtype.Text
	favColours       pgtype.Text
}

func (r postRecord) toAPI() api.Post {
	words := posts.WordCount(r.body)
	return api.Post{
		Id:             r.id,
		Slug:           r.slug,
		Title:          r.title,
		Body:           r.body,
		Author:         authorView(r.authorID, r.authorName, r.authorAvatar, r.authorAvatarSeed, r.favID, r.favName, r.favShort, r.favCrest, r.favColours),
		ReferenceUrl:   optionalString(r.referenceURL),
		ImageUrl:       optionalString(r.imageURL),
		WordCount:      words,
		ReadingMinutes: posts.ReadingMinutes(words),
		CreatedAt:      r.createdAt.Time.UTC(),
	}
}

func postRecordFromListRow(row db.ListPostsRow) postRecord {
	return postRecord{
		id: row.ID, slug: row.Slug, title: row.Title, body: row.Body,
		referenceURL: row.ReferenceUrl, imageURL: row.ImageUrl, createdAt: row.CreatedAt,
		authorID: row.AuthorID, authorName: row.AuthorName, authorAvatar: row.AuthorAvatarUrl, authorAvatarSeed: row.AuthorAvatarSeed,
		favID: row.FavoriteTeamID, favName: row.FavoriteTeamName, favShort: row.FavoriteTeamShortName,
		favCrest: row.FavoriteTeamCrestUrl, favColours: row.FavoriteTeamColours,
	}
}

func postRecordFromSlugRow(row db.GetPostBySlugRow) postRecord {
	return postRecord{
		id: row.ID, slug: row.Slug, title: row.Title, body: row.Body,
		referenceURL: row.ReferenceUrl, imageURL: row.ImageUrl, createdAt: row.CreatedAt,
		authorID: row.AuthorID, authorName: row.AuthorName, authorAvatar: row.AuthorAvatarUrl, authorAvatarSeed: row.AuthorAvatarSeed,
		favID: row.FavoriteTeamID, favName: row.FavoriteTeamName, favShort: row.FavoriteTeamShortName,
		favCrest: row.FavoriteTeamCrestUrl, favColours: row.FavoriteTeamColours,
	}
}

func postRecordFromIDRow(row db.GetPostByIDRow) postRecord {
	return postRecord{
		id: row.ID, slug: row.Slug, title: row.Title, body: row.Body,
		referenceURL: row.ReferenceUrl, imageURL: row.ImageUrl, createdAt: row.CreatedAt,
		authorID: row.AuthorID, authorName: row.AuthorName, authorAvatar: row.AuthorAvatarUrl, authorAvatarSeed: row.AuthorAvatarSeed,
		favID: row.FavoriteTeamID, favName: row.FavoriteTeamName, favShort: row.FavoriteTeamShortName,
		favCrest: row.FavoriteTeamCrestUrl, favColours: row.FavoriteTeamColours,
	}
}

// ListPosts returns a page of Community posts newest first (GET /api/v1/posts).
func (h *Handler) ListPosts(c *gin.Context, params api.ListPostsParams) {
	page, err := parsePostPaging(params.Limit, params.Offset)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_paging", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.ListPosts(ctx, db.ListPostsParams{
		PageLimit:  int32(page.limit + 1),
		PageOffset: int32(page.offset),
	})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read posts")
		return
	}

	hasMore := len(rows) > page.limit
	if hasMore {
		rows = rows[:page.limit]
	}

	items := make([]api.Post, 0, len(rows))
	for _, row := range rows {
		items = append(items, postRecordFromListRow(row).toAPI())
	}

	response := api.PostListResponse{
		Items:   items,
		HasMore: hasMore,
	}
	if hasMore {
		next := page.offset + page.limit
		response.NextOffset = &next
	}

	c.JSON(http.StatusOK, response)
}

// GetPost returns one Community post by slug (GET /api/v1/posts/{slug}).
func (h *Handler) GetPost(c *gin.Context, slug string) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	row, err := h.db.GetPostBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "no post with that slug")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read post")
		return
	}

	c.JSON(http.StatusOK, postRecordFromSlugRow(row).toAPI())
}
