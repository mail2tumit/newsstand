package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

// stubStore is the seam: handlers only ever see this interface, so tests can
// drive them without Postgres.
type stubStore struct {
	pingErr error

	rows        []db.ListArticlesRow
	listErr     error
	listArg     db.ListArticlesParams
	listCalled  bool
	article     db.GetArticleBySlugRow
	articleErr  error
	articleSlug string

	sources    []db.ListSourcesRow
	sourcesErr error
}

func (s *stubStore) PingDB(_ context.Context) (int32, error) {
	if s.pingErr != nil {
		return 0, s.pingErr
	}
	return 1, nil
}

func (s *stubStore) ListArticles(_ context.Context, arg db.ListArticlesParams) ([]db.ListArticlesRow, error) {
	s.listCalled = true
	s.listArg = arg
	if s.listErr != nil {
		return nil, s.listErr
	}
	if s.rows != nil {
		if int(arg.PageLimit) < len(s.rows) {
			return s.rows[:arg.PageLimit], nil
		}
		return s.rows, nil
	}
	rows := make([]db.ListArticlesRow, 0, arg.PageLimit)
	for i := 0; i < int(arg.PageLimit); i++ {
		rows = append(rows, sampleRow(fmt.Sprintf("article-%d", int(arg.PageOffset)+i)))
	}
	return rows, nil
}

func (s *stubStore) GetArticleBySlug(_ context.Context, slug string) (db.GetArticleBySlugRow, error) {
	s.articleSlug = slug
	if s.articleErr != nil {
		return db.GetArticleBySlugRow{}, s.articleErr
	}
	return s.article, nil
}

func (s *stubStore) ListSources(_ context.Context) ([]db.ListSourcesRow, error) {
	if s.sourcesErr != nil {
		return nil, s.sourcesErr
	}
	return s.sources, nil
}

func sampleRow(slug string) db.ListArticlesRow {
	return db.ListArticlesRow{
		ID:          1,
		Slug:        slug,
		Title:       "Premier League title race tightens",
		Summary:     "Two defeats for the top two leave the table closer than it has been all season.",
		SourceUrl:   "https://www.bbc.co.uk/sport/football/seed-1",
		ImageUrl:    pgtype.Text{},
		PublishedAt: pgtype.Timestamptz{Time: time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC), Valid: true},
		League:      "premier-league",
		SourceID:    1,
		SourceName:  "BBC Sport",
		SourceSlug:  "bbc-sport",
	}
}

func sampleArticleRow(slug string) db.GetArticleBySlugRow {
	row := sampleRow(slug)
	return db.GetArticleBySlugRow{
		ID:          row.ID,
		Slug:        row.Slug,
		Title:       row.Title,
		Summary:     row.Summary,
		SourceUrl:   row.SourceUrl,
		ImageUrl:    row.ImageUrl,
		PublishedAt: row.PublishedAt,
		League:      row.League,
		SourceID:    row.SourceID,
		SourceName:  row.SourceName,
		SourceSlug:  row.SourceSlug,
	}
}

func TestGetHealthz(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		pinger       Store
		wantCode     int
		wantStatus   api.HealthResponseStatus
		wantDatabase api.HealthResponseDatabase
	}{
		{
			name:         "returns 200 when database responds",
			pinger:       &stubStore{},
			wantCode:     http.StatusOK,
			wantStatus:   api.Ok,
			wantDatabase: api.Up,
		},
		{
			name:         "returns 503 when database fails",
			pinger:       &stubStore{pingErr: errors.New("connection refused")},
			wantCode:     http.StatusServiceUnavailable,
			wantStatus:   api.Degraded,
			wantDatabase: api.Down,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewHandler(tc.pinger))
			req := httptest.NewRequest(http.MethodGet, "/api/v1/healthz", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status code = %d, want %d", rec.Code, tc.wantCode)
			}

			var body api.HealthResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}

			if body.Status != tc.wantStatus {
				t.Errorf("body.Status = %q, want %q", body.Status, tc.wantStatus)
			}
			if body.Database != tc.wantDatabase {
				t.Errorf("body.Database = %q, want %q", body.Database, tc.wantDatabase)
			}
			if body.Service != "newsstand-api" {
				t.Errorf("body.Service = %q, want %q", body.Service, "newsstand-api")
			}
		})
	}
}

func TestListArticles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		query          string
		store          *stubStore
		wantCode       int
		wantCount      int
		wantHasMore    bool
		wantNextOffset *int
		wantLeagues    []string
		wantSources    []string
	}{
		{
			name:        "default page asks for one extra row and returns twenty",
			query:       "",
			store:       &stubStore{},
			wantCode:    http.StatusOK,
			wantCount:   20,
			wantHasMore: true,
		},
		{
			name:        "explicit limit is honoured",
			query:       "?limit=5",
			store:       &stubStore{},
			wantCode:    http.StatusOK,
			wantCount:   5,
			wantHasMore: true,
		},
		{
			name:        "limit above the cap is clamped to one hundred",
			query:       "?limit=500",
			store:       &stubStore{},
			wantCode:    http.StatusOK,
			wantCount:   100,
			wantHasMore: true,
		},
		{
			name:        "last page reports no more and no next offset",
			query:       "?limit=20&offset=40",
			store:       &stubStore{rows: []db.ListArticlesRow{sampleRow("a"), sampleRow("b")}},
			wantCode:    http.StatusOK,
			wantCount:   2,
			wantHasMore: false,
		},
		{
			name:        "repeated filters are passed through",
			query:       "?league=premier-league&league=champions-league&source=bbc-sport&source=espn",
			store:       &stubStore{},
			wantCode:    http.StatusOK,
			wantCount:   20,
			wantHasMore: true,
			wantLeagues: []string{"premier-league", "champions-league"},
			wantSources: []string{"bbc-sport", "espn"},
		},
		{
			name:     "zero limit is rejected",
			query:    "?limit=0",
			store:    &stubStore{},
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "negative offset is rejected",
			query:    "?offset=-1",
			store:    &stubStore{},
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "offset beyond int32 is rejected instead of wrapping",
			query:    "?offset=2147483648",
			store:    &stubStore{},
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "store failure becomes a server error",
			query:    "",
			store:    &stubStore{listErr: errors.New("boom")},
			wantCode: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewHandler(tc.store))
			req := httptest.NewRequest(http.MethodGet, "/api/v1/articles"+tc.query, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status code = %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode != http.StatusOK {
				return
			}

			var body api.ArticleListResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}

			if len(body.Articles) != tc.wantCount {
				t.Errorf("len(articles) = %d, want %d", len(body.Articles), tc.wantCount)
			}
			if body.HasMore != tc.wantHasMore {
				t.Errorf("hasMore = %v, want %v", body.HasMore, tc.wantHasMore)
			}
			if tc.wantHasMore {
				if body.NextOffset == nil {
					t.Fatalf("nextOffset = nil, want a value")
				}
				if *body.NextOffset != 20 && tc.query == "" {
					t.Errorf("nextOffset = %d, want 20", *body.NextOffset)
				}
			}
			if tc.wantLeagues != nil {
				if fmt.Sprint(tc.store.listArg.Leagues) != fmt.Sprint(tc.wantLeagues) {
					t.Errorf("leagues = %v, want %v", tc.store.listArg.Leagues, tc.wantLeagues)
				}
			}
			if tc.wantSources != nil {
				if fmt.Sprint(tc.store.listArg.Sources) != fmt.Sprint(tc.wantSources) {
					t.Errorf("sources = %v, want %v", tc.store.listArg.Sources, tc.wantSources)
				}
			}

			if len(body.Articles) > 0 {
				first := body.Articles[0]
				if first.Source.Name == "" || first.Source.Slug == "" {
					t.Errorf("article is missing its source attribution: %+v", first.Source)
				}
				if first.ImageUrl != nil {
					t.Errorf("imageUrl = %q, want nil for an article without an image", *first.ImageUrl)
				}
			}
		})
	}
}

func TestListSources(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns every configured outlet", func(t *testing.T) {
		store := &stubStore{sources: []db.ListSourcesRow{
			{ID: 1, Slug: "bbc-sport", Name: "BBC Sport", FeedUrl: "https://feeds.example.com/bbc.xml"},
			{ID: 2, Slug: "espn", Name: "ESPN", FeedUrl: "https://feeds.example.com/espn.xml"},
		}}
		router := NewRouter(NewHandler(store))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sources", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code = %d, want %d", rec.Code, http.StatusOK)
		}

		var body []api.Source
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if len(body) != 2 {
			t.Fatalf("len(sources) = %d, want 2", len(body))
		}
		if body[0].Slug != "bbc-sport" || body[1].Name != "ESPN" {
			t.Errorf("unexpected sources: %+v", body)
		}
	})

	t.Run("store failure becomes a server error", func(t *testing.T) {
		router := NewRouter(NewHandler(&stubStore{sourcesErr: errors.New("boom")}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sources", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status code = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestGetArticle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		path       string
		store      *stubStore
		wantCode   int
		wantSlug   string
		wantSource string
	}{
		{
			name:       "known slug returns the article with its source",
			path:       "/api/v1/articles/premier-league-title-race-tightens-bbc-sport",
			store:      &stubStore{article: sampleArticleRow("premier-league-title-race-tightens-bbc-sport")},
			wantCode:   http.StatusOK,
			wantSlug:   "premier-league-title-race-tightens-bbc-sport",
			wantSource: "BBC Sport",
		},
		{
			name:     "unknown slug is not found",
			path:     "/api/v1/articles/does-not-exist",
			store:    &stubStore{articleErr: pgx.ErrNoRows},
			wantCode: http.StatusNotFound,
		},
		{
			name:     "a malformed slug is not found rather than an error",
			path:     "/api/v1/articles/not%20a%20slug",
			store:    &stubStore{articleErr: pgx.ErrNoRows},
			wantCode: http.StatusNotFound,
		},
		{
			name:     "store failure becomes a server error",
			path:     "/api/v1/articles/anything",
			store:    &stubStore{articleErr: errors.New("boom")},
			wantCode: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewHandler(tc.store))
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status code = %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode != http.StatusOK {
				return
			}

			var body api.Article
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if body.Slug != tc.wantSlug {
				t.Errorf("slug = %q, want %q", body.Slug, tc.wantSlug)
			}
			if body.Source.Name != tc.wantSource {
				t.Errorf("source.name = %q, want %q", body.Source.Name, tc.wantSource)
			}
			if tc.store.articleSlug != tc.wantSlug {
				t.Errorf("store was asked for %q, want %q", tc.store.articleSlug, tc.wantSlug)
			}
		})
	}
}
