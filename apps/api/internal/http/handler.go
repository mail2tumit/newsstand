package httpapi

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/auth"
	"github.com/tumit/newsstand/apps/api/internal/config"
	"github.com/tumit/newsstand/apps/api/internal/db"
	"github.com/tumit/newsstand/apps/api/internal/ratelimit"
	"github.com/tumit/newsstand/apps/api/internal/storage"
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

// MatchStore reads fixtures for the Match Center.
type MatchStore interface {
	ListCompetitions(ctx context.Context) ([]db.ListCompetitionsRow, error)
	ListMatches(ctx context.Context, arg db.ListMatchesParams) ([]db.ListMatchesRow, error)
	GetMatchByID(ctx context.Context, id int64) (db.GetMatchByIDRow, error)
}

// CommunityStore is the seam for users, comments, reactions, and teams.
type CommunityStore interface {
	UpsertUserByGoogleSubject(ctx context.Context, arg db.UpsertUserByGoogleSubjectParams) (int64, error)
	GetUserByID(ctx context.Context, id int64) (db.GetUserByIDRow, error)
	SetFavoriteTeam(ctx context.Context, arg db.SetFavoriteTeamParams) error
	SetDisplayName(ctx context.Context, arg db.SetDisplayNameParams) error
	SetAvatarSeed(ctx context.Context, arg db.SetAvatarSeedParams) error
	ListTeams(ctx context.Context) ([]db.ListTeamsRow, error)
	ListTopLevelComments(ctx context.Context, arg db.ListTopLevelCommentsParams) ([]db.ListTopLevelCommentsRow, error)
	ListReplies(ctx context.Context, parentIds []int64) ([]db.ListRepliesRow, error)
	GetCommentByID(ctx context.Context, id int64) (db.GetCommentByIDRow, error)
	CreateComment(ctx context.Context, arg db.CreateCommentParams) (int64, error)
	UpdateCommentBody(ctx context.Context, arg db.UpdateCommentBodyParams) error
	DeleteComment(ctx context.Context, id int64) error
	CountReactions(ctx context.Context, arg db.CountReactionsParams) (int64, error)
	ViewerUpvoted(ctx context.Context, arg db.ViewerUpvotedParams) (bool, error)
	UpsertArticleReaction(ctx context.Context, arg db.UpsertArticleReactionParams) error
	UpsertMatchReaction(ctx context.Context, arg db.UpsertMatchReactionParams) error
	DeleteArticleReaction(ctx context.Context, arg db.DeleteArticleReactionParams) error
	DeleteMatchReaction(ctx context.Context, arg db.DeleteMatchReactionParams) error
}

// PostStore reads and writes Community posts.
type PostStore interface {
	ListPosts(ctx context.Context, arg db.ListPostsParams) ([]db.ListPostsRow, error)
	GetPostBySlug(ctx context.Context, slug string) (db.GetPostBySlugRow, error)
	GetPostByID(ctx context.Context, id int64) (db.GetPostByIDRow, error)
	CreatePost(ctx context.Context, arg db.CreatePostParams) (int64, error)
	DeletePost(ctx context.Context, id int64) error
}

// Store is everything the HTTP layer needs from the database.
type Store interface {
	DBPinger
	ArticleStore
	MatchStore
	CommunityStore
	PostStore
}

// Handler implements the OpenAPI-generated ServerInterface.
type Handler struct {
	db  Store
	now func() time.Time

	// Auth dependencies, set via options. Zero values mean the feature is
	// unconfigured: sign-in reports unavailable and rate limits are off.
	sessionSecret  []byte
	googleClientID string
	google         auth.GoogleProvider
	secureCookie   bool
	// webOrigin is the public origin of the web app; the OAuth callback
	// redirects to webOrigin + return path (see WithWebOrigin).
	webOrigin       string
	commentLimiter  *ratelimit.Limiter
	reactionLimiter *ratelimit.Limiter
	postLimiter     *ratelimit.Limiter
	uploadLimiter   *ratelimit.Limiter
	stateFunc       func() string
	// storage is the image backend (Neon Object Storage). Nil means uploads
	// are unavailable (503).
	storage storage.Storage
}

// Option configures a Handler.
type Option func(*Handler)

// WithSessionSecret enables session signing/verification and records the
// Google client ID used to build consent redirects.
func WithSessionSecret(secret []byte, googleClientID string) Option {
	return func(h *Handler) {
		h.sessionSecret = secret
		h.googleClientID = googleClientID
	}
}

// WithGoogleProvider installs the Google exchange/profile provider.
func WithGoogleProvider(p auth.GoogleProvider) Option {
	return func(h *Handler) { h.google = p }
}

// WithWebOrigin sets the web app origin the OAuth callback redirects to
// after sign-in. Empty leaves the default (local dev origin).
func WithWebOrigin(origin string) Option {
	return func(h *Handler) {
		if origin = strings.TrimSuffix(origin, "/"); origin != "" {
			h.webOrigin = origin
		}
	}
}

// WithSecureCookie requires the Secure attribute on auth cookies.
func WithSecureCookie(secure bool) Option {
	return func(h *Handler) { h.secureCookie = secure }
}

// WithRateLimiters installs the per-IP write limiters (any may be nil).
// Each write class has its own bucket so post traffic never spends the
// comment or reaction budget.
func WithRateLimiters(comments, reactions, posts *ratelimit.Limiter) Option {
	return func(h *Handler) {
		h.commentLimiter = comments
		h.reactionLimiter = reactions
		h.postLimiter = posts
	}
}

// WithUploadRateLimiter installs the per-IP image upload limiter. It is
// separate from the post limiter so an image post does not spend two tokens
// from the post budget.
func WithUploadRateLimiter(uploads *ratelimit.Limiter) Option {
	return func(h *Handler) { h.uploadLimiter = uploads }
}

// WithStateFunc overrides OAuth state generation (tests).
func WithStateFunc(f func() string) Option {
	return func(h *Handler) { h.stateFunc = f }
}

// WithStorage installs the image storage backend (may be nil).
func WithStorage(s storage.Storage) Option {
	return func(h *Handler) { h.storage = s }
}

// NewHandler constructs a Handler with its required dependencies.
func NewHandler(store Store, opts ...Option) *Handler {
	h := &Handler{
		db:        store,
		now:       func() time.Time { return time.Now().UTC() },
		webOrigin: config.DefaultWebOrigin,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

func (h *Handler) googleConfigured() bool {
	// A too-short signing secret counts as unconfigured: sign/verify refuse
	// it, so sign-in must report unavailable (503) rather than fail later.
	return len(h.sessionSecret) >= auth.MinSessionSecretBytes && h.googleClientID != "" && h.google != nil
}

// NewRouter builds the Gin engine and registers OpenAPI routes.
// cacheControlMiddleware runs inside Recovery so even a recovered panic
// response is stamped private, no-store through the wrapped writer.
func NewRouter(handler api.ServerInterface) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), cacheControlMiddleware())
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
	page, err := parsePaging(params.Limit, params.Offset)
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

// ListCompetitions returns the stored competitions (GET /api/v1/competitions).
func (h *Handler) ListCompetitions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.ListCompetitions(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Code:    "internal_error",
			Message: "could not read competitions",
		})
		return
	}

	competitions := make([]api.Competition, 0, len(rows))
	for _, row := range rows {
		competitions = append(competitions, apiCompetition(row.ID, row.Code, row.Name, row.EmblemUrl))
	}

	c.JSON(http.StatusOK, competitions)
}

// ListMatches returns fixtures ordered by kick-off then ID (GET /api/v1/matches).
func (h *Handler) ListMatches(c *gin.Context, params api.ListMatchesParams) {
	page, err := parsePaging(params.Limit, params.Offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, api.ErrorResponse{
			Code:    "invalid_paging",
			Message: err.Error(),
		})
		return
	}

	arg := db.ListMatchesParams{
		PageLimit:  int32(page.limit + 1),
		PageOffset: int32(page.offset),
	}

	if params.Competition != nil {
		code := strings.ToUpper(strings.TrimSpace(*params.Competition))
		if code == "" {
			c.JSON(http.StatusBadRequest, api.ErrorResponse{
				Code:    "invalid_filter",
				Message: "competition must not be empty",
			})
			return
		}
		arg.Competition = pgtype.Text{String: code, Valid: true}
	}

	if params.Status != nil {
		if !params.Status.Valid() {
			c.JSON(http.StatusBadRequest, api.ErrorResponse{
				Code:    "invalid_filter",
				Message: "unknown match status",
			})
			return
		}
		arg.Status = pgtype.Text{String: string(*params.Status), Valid: true}
	}

	if params.From != nil {
		arg.FromKickoff = pgtype.Timestamptz{Time: params.From.Time.UTC(), Valid: true}
	}
	if params.To != nil {
		// `to` is an inclusive date, so the query compares against the next
		// midnight and excludes it.
		arg.ToKickoff = pgtype.Timestamptz{Time: params.To.Time.AddDate(0, 0, 1).UTC(), Valid: true}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.ListMatches(ctx, arg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Code:    "internal_error",
			Message: "could not read matches",
		})
		return
	}

	hasMore := len(rows) > page.limit
	if hasMore {
		rows = rows[:page.limit]
	}

	matches := make([]api.Match, 0, len(rows))
	for _, row := range rows {
		matches = append(matches, apiMatchFromListRow(row))
	}

	response := api.MatchListResponse{
		Matches: matches,
		HasMore: hasMore,
	}
	if hasMore {
		next := page.offset + page.limit
		response.NextOffset = &next
	}

	c.JSON(http.StatusOK, response)
}

// GetMatch returns one fixture with its competition and both teams
// (GET /api/v1/matches/{id}).
func (h *Handler) GetMatch(c *gin.Context, id int64) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	row, err := h.db.GetMatchByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, api.ErrorResponse{
			Code:    "not_found",
			Message: "no match with that ID",
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Code:    "internal_error",
			Message: "could not read match",
		})
		return
	}

	c.JSON(http.StatusOK, apiMatch(
		row.ID,
		row.KickoffAt,
		row.Status,
		row.HomeScore,
		row.AwayScore,
		apiCompetition(row.CompetitionID, row.CompetitionCode, row.CompetitionName, row.CompetitionEmblemUrl),
		apiTeam(row.HomeTeamID, row.HomeTeamName, row.HomeTeamShortName, row.HomeTeamCrestUrl, row.HomeTeamColours),
		apiTeam(row.AwayTeamID, row.AwayTeamName, row.AwayTeamShortName, row.AwayTeamCrestUrl, row.AwayTeamColours),
	))
}

func apiMatchFromListRow(row db.ListMatchesRow) api.Match {
	return apiMatch(
		row.ID,
		row.KickoffAt,
		row.Status,
		row.HomeScore,
		row.AwayScore,
		apiCompetition(row.CompetitionID, row.CompetitionCode, row.CompetitionName, row.CompetitionEmblemUrl),
		apiTeam(row.HomeTeamID, row.HomeTeamName, row.HomeTeamShortName, row.HomeTeamCrestUrl, row.HomeTeamColours),
		apiTeam(row.AwayTeamID, row.AwayTeamName, row.AwayTeamShortName, row.AwayTeamCrestUrl, row.AwayTeamColours),
	)
}

func apiCompetition(id int64, code, name string, emblemURL pgtype.Text) api.Competition {
	return api.Competition{
		Id:        id,
		Code:      code,
		Name:      name,
		EmblemUrl: optionalString(emblemURL),
	}
}

func apiTeam(id int64, name string, shortName, crestURL, colours pgtype.Text) api.Team {
	return api.Team{
		Id:          id,
		Name:        name,
		ShortName:   optionalString(shortName),
		CrestUrl:    optionalString(crestURL),
		ClubColours: optionalString(colours),
	}
}

func apiMatch(id int64, kickoff pgtype.Timestamptz, status string, homeScore, awayScore pgtype.Int4, competition api.Competition, home, away api.Team) api.Match {
	return api.Match{
		Id:          id,
		KickoffAt:   kickoff.Time.UTC(),
		Status:      api.MatchStatus(status),
		Competition: competition,
		HomeTeam:    home,
		AwayTeam:    away,
		HomeScore:   optionalInt(homeScore),
		AwayScore:   optionalInt(awayScore),
	}
}

type paging struct {
	limit  int
	offset int
}

// parsePaging applies the shared page-size bounds to any list endpoint.
func parsePaging(limit, offset *int) (paging, error) {
	p := paging{limit: defaultPageSize}

	if limit != nil {
		switch {
		case *limit < 1:
			return p, errors.New("limit must be at least 1")
		case *limit > maxPageSize:
			p.limit = maxPageSize
		default:
			p.limit = *limit
		}
	}

	if offset != nil {
		if *offset < 0 {
			return p, errors.New("offset must not be negative")
		}
		if *offset > maxOffset {
			return p, errors.New("offset is too large")
		}
		p.offset = *offset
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

func optionalInt(value pgtype.Int4) *int {
	if !value.Valid {
		return nil
	}
	number := int(value.Int32)
	return &number
}
