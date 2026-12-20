package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tumit/newsstand/apps/api/internal/api"
)

// avatarSeedUser is the wire shape the web app reads: the hidden suffix is an
// internal field on the signed-in user, never a rendered part of their name.
type avatarSeedUser struct {
	AvatarSeed *string `json:"avatarSeed"`
	Name       string  `json:"name"`
}

func TestSetAvatarSeed(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	rec := doReq(router, http.MethodPut, "/api/v1/me/avatar-seed", `{"avatarSeed":"abc123"}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("set status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}

	written := decode[avatarSeedUser](t, rec)
	if written.AvatarSeed == nil || *written.AvatarSeed != "abc123" {
		t.Fatalf("written avatarSeed = %v, want abc123", written.AvatarSeed)
	}

	rec = doReq(router, http.MethodGet, "/api/v1/auth/me", "", token)
	me := decode[avatarSeedUser](t, rec)
	if me.AvatarSeed == nil || *me.AvatarSeed != "abc123" {
		t.Fatalf("me avatarSeed = %v, want abc123", me.AvatarSeed)
	}
}

func TestResetAvatarSeed(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	rec := doReq(router, http.MethodPut, "/api/v1/me/avatar-seed", `{"avatarSeed":"abc123"}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("set status = %d body %s", rec.Code, rec.Body.String())
	}
	rec = doReq(router, http.MethodPut, "/api/v1/me/display-name", `{"name":"Picked"}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("name status = %d body %s", rec.Code, rec.Body.String())
	}
	rec = doReq(router, http.MethodPut, "/api/v1/me/favorite-team", `{"teamId":4}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("team status = %d body %s", rec.Code, rec.Body.String())
	}

	rec = doReq(router, http.MethodPut, "/api/v1/me/avatar-seed", `{"avatarSeed":null}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("reset status = %d body %s", rec.Code, rec.Body.String())
	}
	reset := decode[api.CurrentUser](t, rec)
	if reset.AvatarSeed != nil {
		t.Fatalf("reset avatarSeed = %q, want nil", *reset.AvatarSeed)
	}
	if reset.Name != "Picked" || reset.FavoriteTeam == nil || reset.FavoriteTeam.Name != "Liverpool FC" {
		t.Fatalf("reset changed name or favourite Team: %+v", reset)
	}

	me := decode[api.CurrentUser](t, doReq(router, http.MethodGet, "/api/v1/auth/me", "", token))
	if me.AvatarSeed != nil {
		t.Fatalf("me avatarSeed after reset = %q, want nil", *me.AvatarSeed)
	}
	if me.Name != "Picked" || me.FavoriteTeam == nil {
		t.Fatalf("me after reset = %+v", me)
	}
}

func TestSetAvatarSeedTrimsAndAcceptsMaxLength(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	want := strings.Repeat("x", 64)
	body := `{"avatarSeed":"  ` + want + `  "}`
	rec := doReq(router, http.MethodPut, "/api/v1/me/avatar-seed", body, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
	}
	user := decode[avatarSeedUser](t, rec)
	if user.AvatarSeed == nil || *user.AvatarSeed != want {
		t.Fatalf("avatarSeed = %q, want the trimmed 64 characters", *user.AvatarSeed)
	}
}

func TestSetAvatarSeedRejectsInvalidRequestsWithoutChangingAvatar(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	rec := doReq(router, http.MethodPut, "/api/v1/me/avatar-seed", `{"avatarSeed":"initial"}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("initial set = %d body %s", rec.Code, rec.Body.String())
	}

	cases := []struct {
		name          string
		body          string
		cookie        string
		wantCode      int
		wantErrorCode string
	}{
		{name: "unauthenticated", body: `{"avatarSeed":"other"}`, wantCode: http.StatusUnauthorized, wantErrorCode: "unauthorized"},
		{name: "malformed JSON", body: `{"avatarSeed":`, cookie: token, wantCode: http.StatusBadRequest, wantErrorCode: "invalid_request"},
		{name: "missing suffix key", body: `{}`, cookie: token, wantCode: http.StatusBadRequest, wantErrorCode: "invalid_request"},
		{name: "wrong suffix type", body: `{"avatarSeed":42}`, cookie: token, wantCode: http.StatusBadRequest, wantErrorCode: "invalid_request"},
		{name: "empty suffix", body: `{"avatarSeed":""}`, cookie: token, wantCode: http.StatusBadRequest, wantErrorCode: "invalid_avatar_seed"},
		{name: "blank suffix", body: `{"avatarSeed":"   "}`, cookie: token, wantCode: http.StatusBadRequest, wantErrorCode: "invalid_avatar_seed"},
		{name: "over-long suffix", body: `{"avatarSeed":"` + strings.Repeat("a", 65) + `"}`, cookie: token, wantCode: http.StatusBadRequest, wantErrorCode: "invalid_avatar_seed"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doReq(router, http.MethodPut, "/api/v1/me/avatar-seed", tc.body, tc.cookie)
			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			errBody := decode[api.ErrorResponse](t, rec)
			if errBody.Code != tc.wantErrorCode {
				t.Errorf("error code = %q, want %q", errBody.Code, tc.wantErrorCode)
			}

			me := decode[avatarSeedUser](t, doReq(router, http.MethodGet, "/api/v1/auth/me", "", token))
			if me.AvatarSeed == nil || *me.AvatarSeed != "initial" {
				t.Errorf("avatarSeed after failed write = %v, want initial", me.AvatarSeed)
			}
		})
	}
}

func TestRepeatGoogleSignInPreservesAvatarSeedAndDisplayName(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	id, token := seedUser(t, store, "g1", "Ada")

	for _, write := range []struct{ path, body string }{
		{"/api/v1/me/display-name", `{"name":"Picked"}`},
		{"/api/v1/me/avatar-seed", `{"avatarSeed":"abc123"}`},
	} {
		rec := doReq(router, http.MethodPut, write.path, write.body, token)
		if rec.Code != http.StatusOK {
			t.Fatalf("put %s = %d body %s", write.path, rec.Code, rec.Body.String())
		}
	}

	// Repeating the Google sign-in refreshes the picture URL but must leave
	// the chosen display name and hidden suffix alone.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=ok&state=test-state", nil)
	req.AddCookie(&http.Cookie{Name: stateCookieName, Value: "test-state"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("callback = %d body %s", rec.Code, rec.Body.String())
	}

	me := decode[api.CurrentUser](t, doReq(router, http.MethodGet, "/api/v1/auth/me", "", token))
	if me.Id != id || me.Name != "Picked" {
		t.Errorf("me = %+v, want id %d and name Picked", me, id)
	}
	if me.AvatarSeed == nil || *me.AvatarSeed != "abc123" {
		t.Errorf("avatarSeed = %v, want abc123", me.AvatarSeed)
	}
	if me.AvatarUrl == nil || *me.AvatarUrl != "https://x/a.png" {
		t.Errorf("avatarUrl = %v, want the refreshed Google picture", me.AvatarUrl)
	}
}
