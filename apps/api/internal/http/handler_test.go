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
	"github.com/jackc/pgx/v5/pgconn"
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

	competitions    []db.ListCompetitionsRow
	competitionsErr error

	matches    []db.ListMatchesRow
	matchesErr error
	matchArg   db.ListMatchesParams

	match    db.GetMatchByIDRow
	matchErr error
	matchID  int64

	comm          *communityStubState
	teams         []db.ListTeamsRow
	postConflicts int
	seededPosts   bool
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

func (s *stubStore) ListCompetitions(_ context.Context) ([]db.ListCompetitionsRow, error) {
	if s.competitionsErr != nil {
		return nil, s.competitionsErr
	}
	return s.competitions, nil
}

func (s *stubStore) ListMatches(_ context.Context, arg db.ListMatchesParams) ([]db.ListMatchesRow, error) {
	s.matchArg = arg
	if s.matchesErr != nil {
		return nil, s.matchesErr
	}
	if s.matches != nil {
		if int(arg.PageLimit) < len(s.matches) {
			return s.matches[:arg.PageLimit], nil
		}
		return s.matches, nil
	}
	rows := make([]db.ListMatchesRow, 0, arg.PageLimit)
	for i := 0; i < int(arg.PageLimit); i++ {
		rows = append(rows, sampleMatchRow(int64(i+1)))
	}
	return rows, nil
}

func (s *stubStore) GetMatchByID(_ context.Context, id int64) (db.GetMatchByIDRow, error) {
	s.matchID = id
	if s.matchErr != nil {
		return db.GetMatchByIDRow{}, s.matchErr
	}
	return s.match, nil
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

func sampleMatchRow(id int64) db.ListMatchesRow {
	return db.ListMatchesRow{
		ID:                   id,
		ProviderID:           560000 + id,
		KickoffAt:            pgtype.Timestamptz{Time: time.Date(2026, 12, 12, 17, 30, 0, 0, time.UTC), Valid: true},
		Status:               "scheduled",
		HomeScore:            pgtype.Int4{},
		AwayScore:            pgtype.Int4{},
		CompetitionID:        1,
		CompetitionCode:      "PL",
		CompetitionName:      "Premier League",
		CompetitionEmblemUrl: pgtype.Text{String: "https://crests.football-data.org/PL.png", Valid: true},
		HomeTeamID:           4,
		HomeTeamName:         "Liverpool FC",
		HomeTeamShortName:    pgtype.Text{String: "Liverpool", Valid: true},
		HomeTeamCrestUrl:     pgtype.Text{String: "https://crests.football-data.org/64.png", Valid: true},
		HomeTeamColours:      pgtype.Text{String: "Red / White", Valid: true},
		AwayTeamID:           5,
		AwayTeamName:         "Leeds United FC",
		AwayTeamShortName:    pgtype.Text{String: "Leeds United", Valid: true},
		AwayTeamCrestUrl:     pgtype.Text{String: "https://crests.football-data.org/341.png", Valid: true},
		AwayTeamColours:      pgtype.Text{String: "White / Blue", Valid: true},
	}
}

func sampleGetMatchRow(id int64) db.GetMatchByIDRow {
	row := sampleMatchRow(id)
	return db.GetMatchByIDRow{
		ID:                   row.ID,
		ProviderID:           row.ProviderID,
		KickoffAt:            row.KickoffAt,
		Status:               row.Status,
		HomeScore:            row.HomeScore,
		AwayScore:            row.AwayScore,
		CompetitionID:        row.CompetitionID,
		CompetitionCode:      row.CompetitionCode,
		CompetitionName:      row.CompetitionName,
		CompetitionEmblemUrl: row.CompetitionEmblemUrl,
		HomeTeamID:           row.HomeTeamID,
		HomeTeamName:         row.HomeTeamName,
		HomeTeamShortName:    row.HomeTeamShortName,
		HomeTeamCrestUrl:     row.HomeTeamCrestUrl,
		HomeTeamColours:      row.HomeTeamColours,
		AwayTeamID:           row.AwayTeamID,
		AwayTeamName:         row.AwayTeamName,
		AwayTeamShortName:    row.AwayTeamShortName,
		AwayTeamCrestUrl:     row.AwayTeamCrestUrl,
		AwayTeamColours:      row.AwayTeamColours,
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

func TestListCompetitions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns the stored competitions", func(t *testing.T) {
		store := &stubStore{competitions: []db.ListCompetitionsRow{
			{ID: 1, Code: "CL", Name: "Champions League", EmblemUrl: pgtype.Text{}},
			{ID: 2, Code: "PL", Name: "Premier League", EmblemUrl: pgtype.Text{String: "https://crests.football-data.org/PL.png", Valid: true}},
		}}
		router := NewRouter(NewHandler(store))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/competitions", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		var body []api.Competition
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if len(body) != 2 {
			t.Fatalf("len(competitions) = %d, want 2", len(body))
		}
		if body[0].Code != "CL" || body[1].Name != "Premier League" {
			t.Errorf("unexpected competitions: %+v", body)
		}
		if body[0].EmblemUrl != nil {
			t.Errorf("emblemUrl = %q, want nil for a competition without one", *body[0].EmblemUrl)
		}
		if body[1].EmblemUrl == nil {
			t.Errorf("emblemUrl = nil, want the stored URL")
		}
	})

	t.Run("store failure becomes a server error", func(t *testing.T) {
		router := NewRouter(NewHandler(&stubStore{competitionsErr: errors.New("boom")}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/competitions", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status code = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestListMatches(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name            string
		query           string
		store           *stubStore
		wantCode        int
		wantCount       int
		wantHasMore     bool
		wantCompetition string
		wantStatus      string
		wantFrom        *time.Time
		wantTo          *time.Time
		wantLimit       int32
	}{
		{
			name:        "default page asks for one extra row and returns twenty",
			query:       "",
			store:       &stubStore{},
			wantCode:    http.StatusOK,
			wantCount:   20,
			wantHasMore: true,
			wantLimit:   21,
		},
		{
			name:            "code, status, and date window reach the store",
			query:           "?competition=pl&status=finished&from=2026-12-01&to=2026-12-31&limit=5",
			store:           &stubStore{},
			wantCode:        http.StatusOK,
			wantCount:       5,
			wantHasMore:     true,
			wantCompetition: "PL",
			wantStatus:      "finished",
			wantFrom:        datePtr(2026, 12, 1),
			wantTo:          datePtr(2027, 1, 1),
			wantLimit:       6,
		},
		{
			name:        "last page reports no more",
			query:       "?limit=20&offset=40",
			store:       &stubStore{matches: []db.ListMatchesRow{sampleMatchRow(1), sampleMatchRow(2)}},
			wantCode:    http.StatusOK,
			wantCount:   2,
			wantHasMore: false,
			wantLimit:   21,
		},
		{
			name:     "unknown status is rejected",
			query:    "?status=abandoned",
			store:    &stubStore{},
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "blank competition is rejected",
			query:    "?competition=%20",
			store:    &stubStore{},
			wantCode: http.StatusBadRequest,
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
			store:    &stubStore{matchesErr: errors.New("boom")},
			wantCode: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewHandler(tc.store))
			req := httptest.NewRequest(http.MethodGet, "/api/v1/matches"+tc.query, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status code = %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode != http.StatusOK {
				return
			}

			var body api.MatchListResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}

			if len(body.Matches) != tc.wantCount {
				t.Errorf("len(matches) = %d, want %d", len(body.Matches), tc.wantCount)
			}
			if body.HasMore != tc.wantHasMore {
				t.Errorf("hasMore = %v, want %v", body.HasMore, tc.wantHasMore)
			}
			if tc.wantHasMore {
				if body.NextOffset == nil {
					t.Fatalf("nextOffset = nil, want a value")
				}
				if tc.query == "" && *body.NextOffset != 20 {
					t.Errorf("nextOffset = %d, want 20", *body.NextOffset)
				}
			}

			if tc.store.matchArg.PageLimit != tc.wantLimit {
				t.Errorf("pageLimit = %d, want %d", tc.store.matchArg.PageLimit, tc.wantLimit)
			}
			if tc.wantCompetition != "" && tc.store.matchArg.Competition.String != tc.wantCompetition {
				t.Errorf("competition = %q, want %q", tc.store.matchArg.Competition.String, tc.wantCompetition)
			}
			if tc.wantStatus != "" && tc.store.matchArg.Status.String != tc.wantStatus {
				t.Errorf("status = %q, want %q", tc.store.matchArg.Status.String, tc.wantStatus)
			}
			if tc.wantFrom != nil && !tc.store.matchArg.FromKickoff.Time.Equal(*tc.wantFrom) {
				t.Errorf("from = %s, want %s", tc.store.matchArg.FromKickoff.Time, *tc.wantFrom)
			}
			if tc.wantTo != nil && !tc.store.matchArg.ToKickoff.Time.Equal(*tc.wantTo) {
				t.Errorf("to = %s, want %s", tc.store.matchArg.ToKickoff.Time, *tc.wantTo)
			}

			if len(body.Matches) > 0 {
				first := body.Matches[0]
				if first.Competition.Code == "" || first.HomeTeam.Name == "" || first.AwayTeam.Name == "" {
					t.Errorf("match is missing its context: %+v", first)
				}
				if first.HomeScore != nil || first.AwayScore != nil {
					t.Errorf("scores = %v-%v, want nil for a fixture without a result", first.HomeScore, first.AwayScore)
				}
			}
		})
	}
}

func TestGetMatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		path     string
		store    *stubStore
		wantCode int
		wantID   int64
	}{
		{
			name:     "known ID returns the match with its context",
			path:     "/api/v1/matches/42",
			store:    &stubStore{match: sampleGetMatchRow(42)},
			wantCode: http.StatusOK,
			wantID:   42,
		},
		{
			name:     "unknown ID is not found",
			path:     "/api/v1/matches/999",
			store:    &stubStore{matchErr: pgx.ErrNoRows},
			wantCode: http.StatusNotFound,
			wantID:   999,
		},
		{
			name:     "store failure becomes a server error",
			path:     "/api/v1/matches/1",
			store:    &stubStore{matchErr: errors.New("boom")},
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

			var body api.Match
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if body.Id != tc.wantID {
				t.Errorf("id = %d, want %d", body.Id, tc.wantID)
			}
			if body.Competition.Code != "PL" || body.HomeTeam.Name != "Liverpool FC" || body.AwayTeam.Name != "Leeds United FC" {
				t.Errorf("unexpected match context: %+v", body)
			}
			if body.Status != api.Scheduled {
				t.Errorf("status = %q, want %q", body.Status, api.Scheduled)
			}
			if tc.store.matchID != tc.wantID {
				t.Errorf("store was asked for %d, want %d", tc.store.matchID, tc.wantID)
			}
		})
	}
}

func datePtr(year int, month time.Month, day int) *time.Time {
	value := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return &value
}

// --- Community stub state (in-memory fake behind the same seam) ---

type stubUserRec struct {
	id         int64
	subject    string
	email      string
	name       string
	avatar     pgtype.Text
	avatarSeed pgtype.Text
	favID      pgtype.Int8
}

type stubCommentRec struct {
	id        int64
	authorID  int64
	articleID pgtype.Int8
	matchID   pgtype.Int8
	parentID  pgtype.Int8
	body      string
	editedAt  pgtype.Timestamptz
	createdAt pgtype.Timestamptz
}

type stubReactionRec struct {
	userID    int64
	articleID pgtype.Int8
	matchID   pgtype.Int8
}

type stubPostRec struct {
	id           int64
	authorID     int64
	slug         string
	title        string
	body         string
	referenceURL pgtype.Text
	imageURL     pgtype.Text
	createdAt    pgtype.Timestamptz
}

type communityStubState struct {
	usersByID  map[int64]*stubUserRec
	usersBySub map[string]*stubUserRec
	comments   []stubCommentRec
	reactions  []stubReactionRec
	posts      []stubPostRec
	nextUser   int64
	nextCom    int64
	nextPost   int64
}

func (s *stubStore) commState() *communityStubState {
	if s.comm == nil {
		s.comm = &communityStubState{
			usersByID:  map[int64]*stubUserRec{},
			usersBySub: map[string]*stubUserRec{},
			nextUser:   100,
			nextCom:    0,
		}
	}
	return s.comm
}

func (s *stubStore) stubTeams() []db.ListTeamsRow {
	if s.teams != nil {
		return s.teams
	}
	return []db.ListTeamsRow{
		{ID: 4, Name: "Liverpool FC", ShortName: pgtype.Text{String: "Liverpool", Valid: true}, CrestUrl: pgtype.Text{String: "https://crests.football-data.org/64.png", Valid: true}, ClubColours: pgtype.Text{String: "Red / White", Valid: true}},
		{ID: 5, Name: "Leeds United FC", ShortName: pgtype.Text{String: "Leeds United", Valid: true}},
	}
}

func (s *stubStore) userRow(u *stubUserRec) db.GetUserByIDRow {
	row := db.GetUserByIDRow{ID: u.id, Email: u.email, DisplayName: u.name, AvatarUrl: u.avatar, AvatarSeed: u.avatarSeed, FavoriteTeamID: u.favID}
	if u.favID.Valid {
		for _, t := range s.stubTeams() {
			if t.ID == u.favID.Int64 {
				row.FavoriteTeamName = pgtype.Text{String: t.Name, Valid: true}
				row.FavoriteTeamShortName = t.ShortName
				row.FavoriteTeamCrestUrl = t.CrestUrl
				row.FavoriteTeamColours = t.ClubColours
			}
		}
	}
	return row
}

func (s *stubStore) UpsertUserByGoogleSubject(_ context.Context, arg db.UpsertUserByGoogleSubjectParams) (int64, error) {
	st := s.commState()
	if u, ok := st.usersBySub[arg.GoogleSubject]; ok {
		u.email, u.avatar = arg.Email, arg.AvatarUrl
		return u.id, nil
	}
	st.nextUser++
	u := &stubUserRec{id: st.nextUser, subject: arg.GoogleSubject, email: arg.Email, name: arg.DisplayName, avatar: arg.AvatarUrl}
	st.usersByID[u.id] = u
	st.usersBySub[u.subject] = u
	return u.id, nil
}

func (s *stubStore) GetUserByID(_ context.Context, id int64) (db.GetUserByIDRow, error) {
	st := s.commState()
	u, ok := st.usersByID[id]
	if !ok {
		return db.GetUserByIDRow{}, pgx.ErrNoRows
	}
	return s.userRow(u), nil
}

func (s *stubStore) SetFavoriteTeam(_ context.Context, arg db.SetFavoriteTeamParams) error {
	st := s.commState()
	if u, ok := st.usersByID[arg.ID]; ok {
		u.favID = arg.FavoriteTeamID
	}
	return nil
}

func (s *stubStore) SetDisplayName(_ context.Context, arg db.SetDisplayNameParams) error {
	st := s.commState()
	if u, ok := st.usersByID[arg.ID]; ok {
		u.name = arg.DisplayName
	}
	return nil
}

func (s *stubStore) SetAvatarSeed(_ context.Context, arg db.SetAvatarSeedParams) error {
	st := s.commState()
	if u, ok := st.usersByID[arg.ID]; ok {
		u.avatarSeed = arg.AvatarSeed
	}
	return nil
}

func (s *stubStore) ListTeams(_ context.Context) ([]db.ListTeamsRow, error) {
	return s.stubTeams(), nil
}

func (s *stubStore) commentAuthorFields(c stubCommentRec) (string, pgtype.Text, pgtype.Int8, pgtype.Text, pgtype.Text, pgtype.Text, pgtype.Text, pgtype.Text) {
	st := s.commState()
	u := st.usersByID[c.authorID]
	if u == nil {
		return "", pgtype.Text{}, pgtype.Int8{}, pgtype.Text{}, pgtype.Text{}, pgtype.Text{}, pgtype.Text{}, pgtype.Text{}
	}
	var fn, fs, fc, fcol pgtype.Text
	if u.favID.Valid {
		for _, t := range s.stubTeams() {
			if t.ID == u.favID.Int64 {
				fn = pgtype.Text{String: t.Name, Valid: true}
				fs, fc, fcol = t.ShortName, t.CrestUrl, t.ClubColours
			}
		}
	}
	return u.name, u.avatar, u.favID, fn, fs, fc, fcol, u.avatarSeed
}

func targetMatches(articleID, matchID pgtype.Int8, c stubCommentRec) bool {
	if articleID.Valid {
		return c.articleID.Valid && c.articleID.Int64 == articleID.Int64
	}
	if matchID.Valid {
		return c.matchID.Valid && c.matchID.Int64 == matchID.Int64
	}
	return false
}

func (s *stubStore) ListTopLevelComments(_ context.Context, arg db.ListTopLevelCommentsParams) ([]db.ListTopLevelCommentsRow, error) {
	st := s.commState()
	var matched []stubCommentRec
	for _, c := range st.comments {
		if !c.parentID.Valid && targetMatches(arg.ArticleID, arg.MatchID, c) {
			matched = append(matched, c)
		}
	}
	start := int(arg.PageOffset)
	if start > len(matched) {
		start = len(matched)
	}
	end := start + int(arg.PageLimit)
	if end > len(matched) {
		end = len(matched)
	}
	var rows []db.ListTopLevelCommentsRow
	for _, c := range matched[start:end] {
		name, avatar, favID, fn, fs, fc, fcol, avatarSeed := s.commentAuthorFields(c)
		rows = append(rows, db.ListTopLevelCommentsRow{
			ID: c.id, Body: c.body, ParentID: c.parentID, EditedAt: c.editedAt, CreatedAt: c.createdAt,
			AuthorID: c.authorID, AuthorName: name, AuthorAvatarUrl: avatar, AuthorAvatarSeed: avatarSeed,
			FavoriteTeamID: favID, FavoriteTeamName: fn, FavoriteTeamShortName: fs, FavoriteTeamCrestUrl: fc, FavoriteTeamColours: fcol,
		})
	}
	return rows, nil
}

func (s *stubStore) ListReplies(_ context.Context, parentIds []int64) ([]db.ListRepliesRow, error) {
	st := s.commState()
	want := map[int64]bool{}
	for _, id := range parentIds {
		want[id] = true
	}
	var rows []db.ListRepliesRow
	for _, c := range st.comments {
		if c.parentID.Valid && want[c.parentID.Int64] {
			name, avatar, favID, fn, fs, fc, fcol, avatarSeed := s.commentAuthorFields(c)
			rows = append(rows, db.ListRepliesRow{
				ID: c.id, Body: c.body, ParentID: c.parentID, EditedAt: c.editedAt, CreatedAt: c.createdAt,
				AuthorID: c.authorID, AuthorName: name, AuthorAvatarUrl: avatar, AuthorAvatarSeed: avatarSeed,
				FavoriteTeamID: favID, FavoriteTeamName: fn, FavoriteTeamShortName: fs, FavoriteTeamCrestUrl: fc, FavoriteTeamColours: fcol,
			})
		}
	}
	return rows, nil
}

func (s *stubStore) GetCommentByID(_ context.Context, id int64) (db.GetCommentByIDRow, error) {
	st := s.commState()
	for _, c := range st.comments {
		if c.id == id {
			name, avatar, favID, fn, fs, fc, fcol, avatarSeed := s.commentAuthorFields(c)
			return db.GetCommentByIDRow{
				ID: c.id, Body: c.body, ParentID: c.parentID, EditedAt: c.editedAt, CreatedAt: c.createdAt,
				AuthorID: c.authorID, ArticleID: c.articleID, MatchID: c.matchID,
				AuthorName: name, AuthorAvatarUrl: avatar, AuthorAvatarSeed: avatarSeed,
				FavoriteTeamID: favID, FavoriteTeamName: fn, FavoriteTeamShortName: fs, FavoriteTeamCrestUrl: fc, FavoriteTeamColours: fcol,
			}, nil
		}
	}
	return db.GetCommentByIDRow{}, pgx.ErrNoRows
}

func (s *stubStore) CreateComment(_ context.Context, arg db.CreateCommentParams) (int64, error) {
	st := s.commState()
	st.nextCom++
	now := pgtype.Timestamptz{Time: time.Date(2026, 12, 11, 12, 0, int(st.nextCom), 0, time.UTC), Valid: true}
	st.comments = append(st.comments, stubCommentRec{
		id: st.nextCom, authorID: arg.AuthorID, articleID: arg.ArticleID, matchID: arg.MatchID,
		parentID: arg.ParentID, body: arg.Body, createdAt: now,
	})
	return st.nextCom, nil
}

func (s *stubStore) UpdateCommentBody(_ context.Context, arg db.UpdateCommentBodyParams) error {
	st := s.commState()
	for i := range st.comments {
		if st.comments[i].id == arg.ID {
			st.comments[i].body = arg.Body
			st.comments[i].editedAt = pgtype.Timestamptz{Time: time.Date(2026, 12, 11, 13, 0, 0, 0, time.UTC), Valid: true}
		}
	}
	return nil
}

func (s *stubStore) DeleteComment(_ context.Context, id int64) error {
	st := s.commState()
	keep := st.comments[:0]
	for _, c := range st.comments {
		if c.id == id || (c.parentID.Valid && c.parentID.Int64 == id) {
			continue
		}
		keep = append(keep, c)
	}
	st.comments = keep
	return nil
}

func (s *stubStore) CountReactions(_ context.Context, arg db.CountReactionsParams) (int64, error) {
	st := s.commState()
	var n int64
	for _, r := range st.reactions {
		if targetMatches(arg.ArticleID, arg.MatchID, stubCommentRec{articleID: r.articleID, matchID: r.matchID}) {
			n++
		}
	}
	return n, nil
}

func (s *stubStore) ViewerUpvoted(_ context.Context, arg db.ViewerUpvotedParams) (bool, error) {
	st := s.commState()
	for _, r := range st.reactions {
		if r.userID == arg.UserID && targetMatches(arg.ArticleID, arg.MatchID, stubCommentRec{articleID: r.articleID, matchID: r.matchID}) {
			return true, nil
		}
	}
	return false, nil
}

func (s *stubStore) addReaction(userID int64, articleID, matchID pgtype.Int8) {
	st := s.commState()
	for _, r := range st.reactions {
		if r.userID == userID && r.articleID == articleID && r.matchID == matchID {
			return
		}
	}
	st.reactions = append(st.reactions, stubReactionRec{userID: userID, articleID: articleID, matchID: matchID})
}

func (s *stubStore) removeReaction(userID int64, articleID, matchID pgtype.Int8) {
	st := s.commState()
	keep := st.reactions[:0]
	for _, r := range st.reactions {
		if r.userID == userID && r.articleID == articleID && r.matchID == matchID {
			continue
		}
		keep = append(keep, r)
	}
	st.reactions = keep
}

func (s *stubStore) UpsertArticleReaction(_ context.Context, arg db.UpsertArticleReactionParams) error {
	s.addReaction(arg.UserID, arg.ArticleID, pgtype.Int8{})
	return nil
}

func (s *stubStore) UpsertMatchReaction(_ context.Context, arg db.UpsertMatchReactionParams) error {
	s.addReaction(arg.UserID, pgtype.Int8{}, arg.MatchID)
	return nil
}

func (s *stubStore) DeleteArticleReaction(_ context.Context, arg db.DeleteArticleReactionParams) error {
	s.removeReaction(arg.UserID, arg.ArticleID, pgtype.Int8{})
	return nil
}

func (s *stubStore) DeleteMatchReaction(_ context.Context, arg db.DeleteMatchReactionParams) error {
	s.removeReaction(arg.UserID, pgtype.Int8{}, arg.MatchID)
	return nil
}

// --- Posts stub state ---

func (s *stubStore) postAuthorFields(p stubPostRec) (string, pgtype.Text, pgtype.Int8, pgtype.Text, pgtype.Text, pgtype.Text, pgtype.Text, pgtype.Text) {
	return s.commentAuthorFields(stubCommentRec{authorID: p.authorID})
}

func (s *stubStore) ListPosts(_ context.Context, arg db.ListPostsParams) ([]db.ListPostsRow, error) {
	st := s.commState()
	var matched []stubPostRec
	for i := len(st.posts) - 1; i >= 0; i-- {
		matched = append(matched, st.posts[i])
	}
	start := int(arg.PageOffset)
	if start > len(matched) {
		start = len(matched)
	}
	end := start + int(arg.PageLimit)
	if end > len(matched) {
		end = len(matched)
	}
	var rows []db.ListPostsRow
	for _, p := range matched[start:end] {
		name, avatar, favID, fn, fs, fc, fcol, avatarSeed := s.postAuthorFields(p)
		rows = append(rows, db.ListPostsRow{
			ID: p.id, Slug: p.slug, Title: p.title, Body: p.body,
			ReferenceUrl: p.referenceURL, ImageUrl: p.imageURL, CreatedAt: p.createdAt,
			AuthorID: p.authorID, AuthorName: name, AuthorAvatarUrl: avatar, AuthorAvatarSeed: avatarSeed,
			FavoriteTeamID: favID, FavoriteTeamName: fn, FavoriteTeamShortName: fs, FavoriteTeamCrestUrl: fc, FavoriteTeamColours: fcol,
		})
	}
	return rows, nil
}

func (s *stubStore) GetPostBySlug(_ context.Context, slug string) (db.GetPostBySlugRow, error) {
	st := s.commState()
	if s.seededPosts && len(st.posts) == 0 {
		st.usersByID[1] = &stubUserRec{id: 1, name: "Ada", email: "ada@example.com"}
		st.posts = append(st.posts, stubPostRec{
			id: 1, authorID: 1, slug: "derby-day-a3f9k2", title: "Derby day", body: "hello there",
			createdAt: pgtype.Timestamptz{Time: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC), Valid: true},
		})
	}
	for _, p := range st.posts {
		if p.slug == slug {
			name, avatar, favID, fn, fs, fc, fcol, avatarSeed := s.postAuthorFields(p)
			return db.GetPostBySlugRow{
				ID: p.id, Slug: p.slug, Title: p.title, Body: p.body,
				ReferenceUrl: p.referenceURL, ImageUrl: p.imageURL, CreatedAt: p.createdAt,
				AuthorID: p.authorID, AuthorName: name, AuthorAvatarUrl: avatar, AuthorAvatarSeed: avatarSeed,
				FavoriteTeamID: favID, FavoriteTeamName: fn, FavoriteTeamShortName: fs, FavoriteTeamCrestUrl: fc, FavoriteTeamColours: fcol,
			}, nil
		}
	}
	return db.GetPostBySlugRow{}, pgx.ErrNoRows
}

func (s *stubStore) GetPostByID(_ context.Context, id int64) (db.GetPostByIDRow, error) {
	st := s.commState()
	for _, p := range st.posts {
		if p.id == id {
			name, avatar, favID, fn, fs, fc, fcol, avatarSeed := s.postAuthorFields(p)
			return db.GetPostByIDRow{
				ID: p.id, Slug: p.slug, Title: p.title, Body: p.body,
				ReferenceUrl: p.referenceURL, ImageUrl: p.imageURL, CreatedAt: p.createdAt,
				AuthorID: p.authorID, AuthorName: name, AuthorAvatarUrl: avatar, AuthorAvatarSeed: avatarSeed,
				FavoriteTeamID: favID, FavoriteTeamName: fn, FavoriteTeamShortName: fs, FavoriteTeamCrestUrl: fc, FavoriteTeamColours: fcol,
			}, nil
		}
	}
	return db.GetPostByIDRow{}, pgx.ErrNoRows
}

func (s *stubStore) CreatePost(_ context.Context, arg db.CreatePostParams) (int64, error) {
	st := s.commState()
	if s.postConflicts > 0 {
		s.postConflicts--
		return 0, &pgconn.PgError{Code: "23505", Message: "duplicate slug"}
	}
	for _, p := range st.posts {
		if p.slug == arg.Slug {
			return 0, &pgconn.PgError{Code: "23505", Message: "duplicate slug"}
		}
	}
	st.nextPost++
	now := pgtype.Timestamptz{Time: time.Date(2026, 12, 17, 9, 0, int(st.nextPost), 0, time.UTC), Valid: true}
	st.posts = append(st.posts, stubPostRec{
		id: st.nextPost, authorID: arg.AuthorID, slug: arg.Slug, title: arg.Title, body: arg.Body,
		referenceURL: arg.ReferenceUrl, imageURL: arg.ImageUrl, createdAt: now,
	})
	return st.nextPost, nil
}

func (s *stubStore) DeletePost(_ context.Context, id int64) error {
	st := s.commState()
	keep := st.posts[:0]
	for _, p := range st.posts {
		if p.id == id {
			continue
		}
		keep = append(keep, p)
	}
	st.posts = keep
	return nil
}
