package httpapi

import (
	"context"
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
	// maxOffset keeps the offset within the int32 the SQL query takes, so a
	// huge value is rejected rather than wrapping into a negative OFFSET.
	maxOffset = math.MaxInt32
)

// DBPinger checks whether PostgreSQL is reachable.
type DBPinger interface {
	PingDB(ctx context.Context) (int32, error)
}

// ArticleStore reads articles for the feed and the story page.
type ArticleStore interface {
	ListArticles(ctx context.Context, arg db.ListArticlesParams) ([]db.ListArticlesRow, error)
	GetArticleBySlug(ctx context.Context, slug string) (db.GetArticleBySlugRow, error)
	ListSources(ctx context.Context) ([]db.ListSourcesRow, error)
}

// Store is everything the HTTP layer needs from the database.
type Store interface {
	DBPinger
	ArticleStore
}

// Handler implements the OpenAPI-generated ServerInterface.
type Handler struct {
	db  Store
	now func() time.Time
}

// NewHandler constructs a Handler with its required dependencies.
func NewHandler(store Store) *Handler {
	return &Handler{
		db:  store,
		now: func() time.Time { return time.Now().UTC() },
	}
}

// NewRouter builds the Gin engine and registers OpenAPI routes.
func NewRouter(handler api.ServerInterface) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	api.RegisterHandlers(r, handler)
	return r
}

// GetHealthz returns API and database status (GET /api/v1/healthz).
func (h *Handler) GetHealthz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if h.db == nil {
		c.JSON(http.StatusServiceUnavailable, api.HealthResponse{
			Status:    api.Degraded,
			Service:   "newsstand-api",
			Database:  api.Down,
			Timestamp: h.now(),
		})
		return
	}

	if _, err := h.db.PingDB(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, api.HealthResponse{
			Status:    api.Degraded,
			Service:   "newsstand-api",
			Database:  api.Down,
			Timestamp: h.now(),
		})
		return
	}

	c.JSON(http.StatusOK, api.HealthResponse{
		Status:    api.Ok,
		Service:   "newsstand-api",
		Database:  api.Up,
		Timestamp: h.now(),
	})
}

// ListArticles returns a page of articles newest first (GET /api/v1/articles).
func (h *Handler) ListArticles(c *gin.Context, params api.ListArticlesParams) {
	page, err := parsePaging(params)
	if err != nil {
		c.JSON(http.StatusBadRequest, api.ErrorResponse{
			Code:    "invalid_paging",
			Message: err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.ListArticles(ctx, db.ListArticlesParams{
		Leagues:    derefStrings(params.League),
		Sources:    derefStrings(params.Source),
		PageLimit:  int32(page.limit + 1),
		PageOffset: int32(page.offset),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Code:    "internal_error",
			Message: "could not read articles",
		})
		return
	}

	hasMore := len(rows) > page.limit
	if hasMore {
		rows = rows[:page.limit]
	}

	articles := make([]api.Article, 0, len(rows))
	for _, row := range rows {
		articles = append(articles, api.Article{
			Slug:        row.Slug,
			Title:       row.Title,
			Summary:     row.Summary,
			SourceUrl:   row.SourceUrl,
			ImageUrl:    optionalString(row.ImageUrl),
			PublishedAt: row.PublishedAt.Time.UTC(),
			League:      row.League,
			Source: api.Source{
				Id:   row.SourceID,
				Name: row.SourceName,
				Slug: row.SourceSlug,
			},
		})
	}

	response := api.ArticleListResponse{
		Articles: articles,
		HasMore:  hasMore,
	}
	if hasMore {
		next := page.offset + page.limit
		response.NextOffset = &next
	}

	c.JSON(http.StatusOK, response)
}

// ListSources returns the configured outlets (GET /api/v1/sources). The feed's
// outlet filter uses this rather than guessing outlets from the current page.
func (h *Handler) ListSources(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.ListSources(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Code:    "internal_error",
			Message: "could not read sources",
		})
		return
	}

	sources := make([]api.Source, 0, len(rows))
	for _, row := range rows {
		sources = append(sources, api.Source{
			Id:   row.ID,
			Name: row.Name,
			Slug: row.Slug,
		})
	}

	c.JSON(http.StatusOK, sources)
}

// GetArticle returns one article by slug (GET /api/v1/articles/{slug}).
func (h *Handler) GetArticle(c *gin.Context, slug string) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	row, err := h.db.GetArticleBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, api.ErrorResponse{
			Code:    "not_found",
			Message: "no article with that slug",
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Code:    "internal_error",
			Message: "could not read article",
		})
		return
	}

	c.JSON(http.StatusOK, api.Article{
		Slug:        row.Slug,
		Title:       row.Title,
		Summary:     row.Summary,
		SourceUrl:   row.SourceUrl,
		ImageUrl:    optionalString(row.ImageUrl),
		PublishedAt: row.PublishedAt.Time.UTC(),
		League:      row.League,
		Source: api.Source{
			Id:   row.SourceID,
			Name: row.SourceName,
			Slug: row.SourceSlug,
		},
	})
}

type paging struct {
	limit  int
	offset int
}

func parsePaging(params api.ListArticlesParams) (paging, error) {
	p := paging{limit: defaultPageSize}

	if params.Limit != nil {
		switch {
		case *params.Limit < 1:
			return p, errors.New("limit must be at least 1")
		case *params.Limit > maxPageSize:
			p.limit = maxPageSize
		default:
			p.limit = *params.Limit
		}
	}

	if params.Offset != nil {
		if *params.Offset < 0 {
			return p, errors.New("offset must not be negative")
		}
		if *params.Offset > maxOffset {
			return p, errors.New("offset is too large")
		}
		p.offset = *params.Offset
	}

	return p, nil
}

func derefStrings(values *[]string) []string {
	if values == nil {
		return []string{}
	}
	return *values
}

func optionalString(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}
