package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/auth"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

const (
	sessionCookieName = "newsstand_session"
	stateCookieName   = "newsstand_oauth_state"
	returnCookieName  = "newsstand_auth_return"
	oauthCookiePath   = "/api/v1/auth/google"
	defaultReturnTo   = "/articles"
)

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, api.ErrorResponse{Code: code, Message: message})
}

// viewerID resolves the optional session: an absent, invalid, or expired
// cookie reads as anonymous, never as an error.
func (h *Handler) viewerID(c *gin.Context) (int64, bool) {
	raw, err := c.Cookie(sessionCookieName)
	if err != nil || raw == "" {
		return 0, false
	}
	id, err := auth.VerifySession(h.sessionSecret, raw, h.now())
	if err != nil {
		return 0, false
	}
	return id, true
}

// requireUser insists on a valid session for a write, answering 401.
func (h *Handler) requireUser(c *gin.Context) (int64, bool) {
	id, ok := h.viewerID(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "unauthorized", "sign-in required")
		return 0, false
	}
	return id, true
}

func newState() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// safeReturnTo accepts only local paths with cookie-safe characters.
func safeReturnTo(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.Contains(raw, "\\") {
		return defaultReturnTo
	}
	for _, r := range raw {
		if r <= ' ' || r == '"' || r == ';' || r == ',' {
			return defaultReturnTo
		}
	}
	return raw
}

func (h *Handler) setAuthCookie(c *gin.Context, name, value, path string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, maxAge, path, "", h.secureCookie, true)
}

// redirectURI is the OAuth callback URL registered with Google. It is
// derived from the configured web origin, not the request Host: browsers
// reach the API through the web origin's /api rewrite, so Google calls
// back on the web origin and the rewrite proxies it here. This keeps the
// flow working when the API itself is not publicly reachable, and the
// authorize/exchange URIs always match because both come from config.
func (h *Handler) redirectURI() string {
	return h.webOrigin + "/api/v1/auth/google/callback"
}

// LoginGoogle starts Google sign-in (GET /api/v1/auth/google/login).
func (h *Handler) LoginGoogle(c *gin.Context, params api.LoginGoogleParams) {
	if !h.googleConfigured() {
		writeError(c, http.StatusServiceUnavailable, "auth_unavailable", "sign-in is not configured")
		return
	}
	state := newState()
	if h.stateFunc != nil {
		state = h.stateFunc()
	}
	returnTo := defaultReturnTo
	if params.ReturnTo != nil {
		returnTo = safeReturnTo(*params.ReturnTo)
	}
	h.setAuthCookie(c, stateCookieName, state, oauthCookiePath, 600)
	h.setAuthCookie(c, returnCookieName, returnTo, oauthCookiePath, 600)
	c.Redirect(http.StatusFound, auth.AuthCodeURL(h.googleClientID, h.redirectURI(), state))
}

// GoogleCallback completes sign-in (GET /api/v1/auth/google/callback).
func (h *Handler) GoogleCallback(c *gin.Context, params api.GoogleCallbackParams) {
	if !h.googleConfigured() {
		writeError(c, http.StatusServiceUnavailable, "auth_unavailable", "sign-in is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	expectedState, err := c.Cookie(stateCookieName)
	returnTo := defaultReturnTo
	if raw, rerr := c.Cookie(returnCookieName); rerr == nil {
		returnTo = safeReturnTo(raw)
	}
	h.setAuthCookie(c, stateCookieName, "", oauthCookiePath, -1)
	h.setAuthCookie(c, returnCookieName, "", oauthCookiePath, -1)
	if err != nil || expectedState == "" || params.State != expectedState {
		writeError(c, http.StatusBadRequest, "invalid_state", "sign-in state mismatch; please try again")
		return
	}

	profile, err := h.google.Exchange(ctx, params.Code, h.redirectURI())
	if errors.Is(err, auth.ErrGoogleExchange) {
		writeError(c, http.StatusBadRequest, "invalid_code", "could not complete sign-in with Google")
		return
	}
	if err != nil {
		writeError(c, http.StatusBadGateway, "google_unavailable", "could not read your Google profile")
		return
	}
	name := profile.Name
	if name == "" {
		name = profile.Email
	}
	userID, err := h.db.UpsertUserByGoogleSubject(ctx, db.UpsertUserByGoogleSubjectParams{
		GoogleSubject: profile.Subject,
		Email:         profile.Email,
		DisplayName:   name,
		AvatarUrl:     pgtype.Text{String: profile.AvatarURL, Valid: profile.AvatarURL != ""},
	})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not create your account")
		return
	}
	token, err := auth.SignSession(h.sessionSecret, userID, h.now())
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not start your session")
		return
	}
	h.setAuthCookie(c, sessionCookieName, token, "/", int(auth.SessionExpiry/time.Second))
	// returnTo is a bare local path; prefix the web origin or the browser
	// would resolve it against this API origin instead of the web app.
	c.Redirect(http.StatusFound, h.webOrigin+returnTo)
}

// Logout clears the session cookie (POST /api/v1/auth/logout).
func (h *Handler) Logout(c *gin.Context) {
	h.setAuthCookie(c, sessionCookieName, "", "/", -1)
	c.Status(http.StatusNoContent)
}

func currentUser(row db.GetUserByIDRow) api.CurrentUser {
	user := api.CurrentUser{
		Id:         row.ID,
		Email:      openapi_types.Email(row.Email),
		Name:       row.DisplayName,
		AvatarUrl:  optionalString(row.AvatarUrl),
		AvatarSeed: optionalString(row.AvatarSeed),
	}
	if row.FavoriteTeamID.Valid {
		team := apiTeam(row.FavoriteTeamID.Int64, row.FavoriteTeamName.String, row.FavoriteTeamShortName, row.FavoriteTeamCrestUrl, pgtype.Text{String: row.FavoriteTeamColours.String, Valid: row.FavoriteTeamID.Valid && row.FavoriteTeamColours.Valid})
		user.FavoriteTeam = &team
	}
	return user
}

// GetMe returns the signed-in user (GET /api/v1/auth/me).
func (h *Handler) GetMe(c *gin.Context) {
	userID, ok := h.viewerID(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "unauthorized", "sign-in required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	row, err := h.db.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusUnauthorized, "unauthorized", "sign-in required")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read your account")
		return
	}
	c.JSON(http.StatusOK, currentUser(row))
}

// SetDisplayName sets the viewer's display name (PUT /api/v1/me/display-name).
func (h *Handler) SetDisplayName(c *gin.Context) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	var req api.SetDisplayNameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a JSON body with name")
		return
	}
	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 32 {
		writeError(c, http.StatusBadRequest, "invalid_name", "name must be between 2 and 32 characters")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.db.SetDisplayName(ctx, db.SetDisplayNameParams{DisplayName: name, ID: userID}); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not save your name")
		return
	}
	row, err := h.db.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusUnauthorized, "unauthorized", "sign-in required")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read your account")
		return
	}
	c.JSON(http.StatusOK, currentUser(row))
}

// SetAvatarSeed sets or clears the hidden suffix used to generate the
// viewer's Animal Avatar (PUT /api/v1/me/avatar-seed). A null suffix resets
// the avatar to the Google profile picture; the display name and picture URL
// are left untouched.
func (h *Handler) SetAvatarSeed(c *gin.Context) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	// Bind the raw body first so an absent key is not mistaken for `null`:
	// both leave a *string nil, but only an explicit null is a reset.
	var fields map[string]json.RawMessage
	if err := c.ShouldBindJSON(&fields); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a JSON body with avatarSeed")
		return
	}
	raw, present := fields["avatarSeed"]
	if !present {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a JSON body with avatarSeed")
		return
	}
	var req api.SetAvatarSeedRequest
	if err := json.Unmarshal(raw, &req.AvatarSeed); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected avatarSeed to be a string or null")
		return
	}

	suffix := pgtype.Text{}
	if req.AvatarSeed != nil {
		trimmed := strings.TrimSpace(*req.AvatarSeed)
		if utf8.RuneCountInString(trimmed) < 1 || utf8.RuneCountInString(trimmed) > 64 {
			writeError(c, http.StatusBadRequest, "invalid_avatar_seed", "avatarSeed must be between 1 and 64 characters")
			return
		}
		suffix = pgtype.Text{String: trimmed, Valid: true}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.db.SetAvatarSeed(ctx, db.SetAvatarSeedParams{AvatarSeed: suffix, ID: userID}); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not save your avatar")
		return
	}
	row, err := h.db.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusUnauthorized, "unauthorized", "sign-in required")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read your account")
		return
	}
	c.JSON(http.StatusOK, currentUser(row))
}

// SetFavoriteTeam sets or clears the viewer's favourite Team
// (PUT /api/v1/me/favorite-team).
func (h *Handler) SetFavoriteTeam(c *gin.Context) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	var req api.SetFavoriteTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a JSON body with teamId")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	fav := pgtype.Int8{}
	if req.TeamId != nil {
		teams, err := h.db.ListTeams(ctx)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", "could not read teams")
			return
		}
		found := false
		for _, t := range teams {
			if t.ID == *req.TeamId {
				found = true
				break
			}
		}
		if !found {
			writeError(c, http.StatusNotFound, "not_found", "no team with that ID")
			return
		}
		fav = pgtype.Int8{Int64: *req.TeamId, Valid: true}
	}
	if err := h.db.SetFavoriteTeam(ctx, db.SetFavoriteTeamParams{FavoriteTeamID: fav, ID: userID}); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not save your favourite team")
		return
	}
	row, err := h.db.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(c, http.StatusUnauthorized, "unauthorized", "sign-in required")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read your account")
		return
	}
	c.JSON(http.StatusOK, currentUser(row))
}

// ListTeams returns every stored team (GET /api/v1/teams).
func (h *Handler) ListTeams(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.db.ListTeams(ctx)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read teams")
		return
	}
	teams := make([]api.Team, 0, len(rows))
	for _, row := range rows {
		teams = append(teams, apiTeam(row.ID, row.Name, row.ShortName, row.CrestUrl, row.ClubColours))
	}
	c.JSON(http.StatusOK, teams)
}
