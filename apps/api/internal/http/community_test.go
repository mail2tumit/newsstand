package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/auth"
	"github.com/tumit/newsstand/apps/api/internal/db"
	"github.com/tumit/newsstand/apps/api/internal/ratelimit"
)

// testSessionSecret signs test sessions; it clears the minimum secret
// length auth.SignSession enforces (>= auth.MinSessionSecretBytes).
var testSessionSecret = []byte("test-secret-for-signing-tests-only")

type fakeGoogle struct {
	profile auth.GoogleProfile
	// lastRedirectURI records the redirect_uri the handler sent to the
	// token exchange, so tests can pin it against the authorize URL.
	lastRedirectURI string
}

func (f *fakeGoogle) Exchange(_ context.Context, code, redirectURI string) (auth.GoogleProfile, error) {
	f.lastRedirectURI = redirectURI
	if code == "bad" {
		return auth.GoogleProfile{}, auth.ErrGoogleExchange
	}
	return f.profile, nil
}

type fakeTurnstile struct{ err error }

func (f fakeTurnstile) Verify(_ context.Context, token string) error {
	if f.err != nil {
		return f.err
	}
	if token == "good" {
		return nil
	}
	return auth.ErrTurnstileInvalid
}

func communityRouter(t *testing.T, store *stubStore, opts ...Option) *gin.Engine {
	t.Helper()
	router, _ := communityRouterWithFake(t, store, opts...)
	return router
}

// communityRouterWithFake is communityRouter plus a handle on the fake
// Google provider, for tests asserting what the handler sent to exchange.
func communityRouterWithFake(t *testing.T, store *stubStore, opts ...Option) (*gin.Engine, *fakeGoogle) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	fake := &fakeGoogle{profile: auth.GoogleProfile{Subject: "g1", Email: "a@example.com", Name: "Ada Fan", AvatarURL: "https://x/a.png"}}
	base := []Option{
		WithSessionSecret(testSessionSecret, "client-id"),
		WithGoogleProvider(fake),
		WithStateFunc(func() string { return "test-state" }),
	}
	return NewRouter(NewHandler(store, append(base, opts...)...)), fake
}

func seedUser(t *testing.T, store *stubStore, subject, name string) (int64, string) {
	t.Helper()
	id, err := store.UpsertUserByGoogleSubject(context.Background(), db.UpsertUserByGoogleSubjectParams{
		GoogleSubject: subject, Email: name + "@example.com", DisplayName: name,
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	token, err := auth.SignSession(testSessionSecret, id, time.Now().UTC())
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return id, token
}

func doReq(router *gin.Engine, method, path, body, cookie string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return out
}

func TestGoogleLoginAndCallback(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)

	rec := doReq(router, http.MethodGet, "/api/v1/auth/google/login?returnTo=/articles/hello", "", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("login status = %d body %s", rec.Code, rec.Body.String())
	}
	// The OAuth redirect_uri is bound to the web origin (single-origin
	// flow through the /api rewrite), not the API's own host.
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "accounts.google.com") || !strings.Contains(loc, "state=test-state") || !strings.Contains(loc, "redirect_uri=http%3A%2F%2Flocalhost%3A3000%2Fapi%2Fv1%2Fauth%2Fgoogle%2Fcallback") {
		t.Fatalf("login redirect unexpected: %s", loc)
	}
	var cookies []*http.Cookie
	for _, h := range rec.Header().Values("Set-Cookie") {
		if strings.HasPrefix(h, stateCookieName+"=") || strings.HasPrefix(h, returnCookieName+"=") {
			r := httptest.NewRecorder()
			r.Header().Set("Set-Cookie", h)
			parsed := r.Result().Cookies()
			cookies = append(cookies, parsed...)
		}
	}
	if len(cookies) != 2 {
		t.Fatalf("expected state+return cookies, got %v", rec.Header().Values("Set-Cookie"))
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=ok&state=test-state", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "http://localhost:3000/articles/hello" {
		t.Fatalf("callback = %d loc %q body %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	setCookie := strings.Join(rec.Header().Values("Set-Cookie"), "\n")
	for _, want := range []string{sessionCookieName + "=", "HttpOnly", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(setCookie, want) {
			t.Fatalf("session cookie missing %q in %q", want, setCookie)
		}
	}
	var session string
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookieName {
			session = c.Value
		}
	}
	me := doReq(router, http.MethodGet, "/api/v1/auth/me", "", session)
	if me.Code != http.StatusOK {
		t.Fatalf("me status = %d body %s", me.Code, me.Body.String())
	}
	user := decode[api.CurrentUser](t, me)
	if user.Name != "Ada Fan" || string(user.Email) != "a@example.com" {
		t.Fatalf("me = %+v", user)
	}

	// Repeat sign-in upserts rather than duplicating.
	id1, _ := seedUser(t, store, "g1", "Ada Fan")
	if user.Id != id1 {
		t.Fatalf("repeat sign-in created %d, want %d", id1, user.Id)
	}
}

// TestCustomWebOriginOAuth pins the prod-shaped flow: a custom
// WEB_ORIGIN (with trailing slash) drives both the authorize
// redirect_uri and the token-exchange redirect_uri, and the post-login
// redirect lands on that origin.
func TestCustomWebOriginOAuth(t *testing.T) {
	store := &stubStore{}
	router, fake := communityRouterWithFake(t, store, WithWebOrigin("https://newsstand.example.com/"))

	rec := doReq(router, http.MethodGet, "/api/v1/auth/google/login?returnTo=/articles/hello", "", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("login status = %d body %s", rec.Code, rec.Body.String())
	}
	wantRedirectURI := "https://newsstand.example.com/api/v1/auth/google/callback"
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "redirect_uri=https%3A%2F%2Fnewsstand.example.com%2Fapi%2Fv1%2Fauth%2Fgoogle%2Fcallback") {
		t.Fatalf("login redirect_uri not custom origin: %s", loc)
	}
	var cookies []*http.Cookie
	for _, h := range rec.Header().Values("Set-Cookie") {
		if strings.HasPrefix(h, stateCookieName+"=") || strings.HasPrefix(h, returnCookieName+"=") {
			r := httptest.NewRecorder()
			r.Header().Set("Set-Cookie", h)
			cookies = append(cookies, r.Result().Cookies()...)
		}
	}
	if len(cookies) != 2 {
		t.Fatalf("expected state+return cookies, got %v", rec.Header().Values("Set-Cookie"))
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=ok&state=test-state", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if fake.lastRedirectURI != wantRedirectURI {
		t.Fatalf("exchange redirect_uri = %q, want %q", fake.lastRedirectURI, wantRedirectURI)
	}
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://newsstand.example.com/articles/hello" {
		t.Fatalf("callback = %d loc %q body %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
}

func TestGoogleCallbackRejectsBadState(t *testing.T) {
	router := communityRouter(t, &stubStore{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=ok&state=wrong", nil)
	req.AddCookie(&http.Cookie{Name: stateCookieName, Value: "test-state"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
	}
}

func TestSignInUnavailableWithoutCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(NewHandler(&stubStore{article: sampleArticleRow("x")}))
	rec := doReq(router, http.MethodGet, "/api/v1/auth/google/login", "", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("login status = %d", rec.Code)
	}
	me := doReq(router, http.MethodGet, "/api/v1/auth/me", "", "")
	if me.Code != http.StatusUnauthorized {
		t.Fatalf("me status = %d", me.Code)
	}
	cb := doReq(router, http.MethodGet, "/api/v1/auth/google/callback?code=ok&state=x", "", "")
	if cb.Code != http.StatusServiceUnavailable {
		t.Fatalf("callback status = %d body %s", cb.Code, cb.Body.String())
	}
	art := doReq(router, http.MethodGet, "/api/v1/articles/x", "", "")
	if art.Code != http.StatusOK {
		t.Fatalf("anonymous article read status = %d", art.Code)
	}
}

func TestExpiredSessionReadsAsAnonymous(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	id, _ := store.UpsertUserByGoogleSubject(context.Background(), db.UpsertUserByGoogleSubjectParams{GoogleSubject: "g9", Email: "e@x.com", DisplayName: "Old"})
	expired, err := auth.SignSession(testSessionSecret, id, time.Now().Add(-8*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	rec := doReq(router, http.MethodGet, "/api/v1/auth/me", "", expired)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
	}
}

func TestCommentFlowOnArticle(t *testing.T) {
	store := &stubStore{article: sampleArticleRow("hello")}
	router := communityRouter(t, store)
	_, token1 := seedUser(t, store, "g1", "Ada")
	_, token2 := seedUser(t, store, "g2", "Bob")

	// Anonymous write -> 401.
	rec := doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"hi"}`, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon post = %d", rec.Code)
	}

	rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":" first "}`, token1)
	if rec.Code != http.StatusCreated {
		t.Fatalf("post = %d body %s", rec.Code, rec.Body.String())
	}
	top := decode[api.CommunityComment](t, rec)
	if top.Body != "first" || !top.Mine {
		t.Fatalf("top = %+v", top)
	}

	rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"reply","parentId":`+itoa(top.Id)+`}`, token2)
	if rec.Code != http.StatusCreated {
		t.Fatalf("reply = %d body %s", rec.Code, rec.Body.String())
	}
	reply := decode[api.CommunityComment](t, rec)

	// Reply to a reply -> 400; missing parent -> 404.
	rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"deep","parentId":`+itoa(reply.Id)+`}`, token1)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("reply-to-reply = %d body %s", rec.Code, rec.Body.String())
	}
	rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"orphan","parentId":9999}`, token1)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing parent = %d body %s", rec.Code, rec.Body.String())
	}

	// Thread read: anonymous sees it, mine=false; author sees mine=true.
	rec = doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", "")
	thread := decode[api.CommentThreadResponse](t, rec)
	if len(thread.Comments) != 1 || len(thread.Comments[0].Replies) != 1 || thread.Comments[0].Mine {
		t.Fatalf("anon thread = %+v", thread)
	}
	rec = doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", token1)
	thread = decode[api.CommentThreadResponse](t, rec)
	if !thread.Comments[0].Mine || thread.Comments[0].Replies[0].Mine {
		t.Fatalf("author thread mine flags wrong: %+v", thread.Comments[0])
	}

	// Other user cannot edit -> 403; owner can.
	rec = doReq(router, http.MethodPatch, "/api/v1/comments/"+itoa(top.Id), `{"body":"hijack"}`, token2)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("foreign edit = %d body %s", rec.Code, rec.Body.String())
	}
	rec = doReq(router, http.MethodPatch, "/api/v1/comments/"+itoa(top.Id), `{"body":"edited"}`, token1)
	if rec.Code != http.StatusOK {
		t.Fatalf("edit = %d body %s", rec.Code, rec.Body.String())
	}
	if decode[api.CommunityComment](t, rec).EditedAt == nil {
		t.Fatalf("edited comment has no editedAt")
	}

	// Deleting top-level cascades to replies.
	rec = doReq(router, http.MethodDelete, "/api/v1/comments/"+itoa(top.Id), "", token1)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d body %s", rec.Code, rec.Body.String())
	}
	rec = doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", "")
	thread = decode[api.CommentThreadResponse](t, rec)
	if len(thread.Comments) != 0 {
		t.Fatalf("thread after cascade delete = %+v", thread)
	}
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }

func TestCommentValidationAndMatchThread(t *testing.T) {
	store := &stubStore{match: sampleGetMatchRow(7)}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	rec := doReq(router, http.MethodPost, "/api/v1/matches/7/comments", `{"body":"   "}`, token)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("blank = %d", rec.Code)
	}
	long := `{"body":"` + strings.Repeat("a", 2001) + `"}`
	rec = doReq(router, http.MethodPost, "/api/v1/matches/7/comments", long, token)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("too long = %d", rec.Code)
	}
	rec = doReq(router, http.MethodPost, "/api/v1/matches/7/comments", `{"body":"come on you reds"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("match post = %d body %s", rec.Code, rec.Body.String())
	}
	rec = doReq(router, http.MethodGet, "/api/v1/matches/7/comments", "", "")
	thread := decode[api.CommentThreadResponse](t, rec)
	if len(thread.Comments) != 1 || thread.Comments[0].Body != "come on you reds" {
		t.Fatalf("match thread = %+v", thread)
	}
}

func TestReactionsAndFavouriteTeam(t *testing.T) {
	store := &stubStore{article: sampleArticleRow("hello")}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	rec := doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", `{}`, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon reaction = %d", rec.Code)
	}
	for i := 0; i < 2; i++ {
		rec = doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", `{}`, token)
		st := decode[api.ReactionState](t, rec)
		if rec.Code != http.StatusOK || st.Count != 1 || !st.Upvoted {
			t.Fatalf("upvote %d = %d %+v", i, rec.Code, st)
		}
	}
	rec = doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", token)
	thread := decode[api.CommentThreadResponse](t, rec)
	if thread.ReactionCount != 1 || !thread.ViewerUpvoted {
		t.Fatalf("thread reaction = %+v", thread.ReactionCount)
	}
	rec = doReq(router, http.MethodDelete, "/api/v1/articles/hello/reaction", `{}`, token)
	st := decode[api.ReactionState](t, rec)
	if st.Count != 0 || st.Upvoted {
		t.Fatalf("withdraw = %+v", st)
	}

	rec = doReq(router, http.MethodPut, "/api/v1/me/favorite-team", `{"teamId":4}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("fav set = %d body %s", rec.Code, rec.Body.String())
	}
	user := decode[api.CurrentUser](t, rec)
	if user.FavoriteTeam == nil || user.FavoriteTeam.Name != "Liverpool FC" {
		t.Fatalf("fav = %+v", user)
	}
	rec = doReq(router, http.MethodPut, "/api/v1/me/favorite-team", `{"teamId":999}`, token)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("fav missing team = %d", rec.Code)
	}
	rec = doReq(router, http.MethodPut, "/api/v1/me/favorite-team", `{"teamId":null}`, token)
	user = decode[api.CurrentUser](t, rec)
	if user.FavoriteTeam != nil {
		t.Fatalf("fav cleared = %+v", user.FavoriteTeam)
	}

	rec = doReq(router, http.MethodGet, "/api/v1/teams", "", "")
	teams := decode[[]api.Team](t, rec)
	if len(teams) != 2 {
		t.Fatalf("teams = %+v", teams)
	}
	_ = errors.Is
}

func TestBotDefenseAndRateLimit(t *testing.T) {
	store := &stubStore{article: sampleArticleRow("hello")}
	_, token := seedUser(t, store, "g1", "Ada")

	// Turnstile rejects -> 403 and nothing stored.
	router := communityRouter(t, store, WithTurnstileVerifier(fakeTurnstile{}))
	rec := doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"spam"}`, token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("bad turnstile = %d body %s", rec.Code, rec.Body.String())
	}
	thread := decode[api.CommentThreadResponse](t, doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", ""))
	if len(thread.Comments) != 0 {
		t.Fatalf("spam stored: %+v", thread)
	}
	rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"real","turnstileToken":"good"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("good turnstile = %d body %s", rec.Code, rec.Body.String())
	}

	// Verifier unavailable -> 502 fail-closed.
	router = communityRouter(t, store, WithTurnstileVerifier(fakeTurnstile{err: auth.ErrTurnstileUnavailable}))
	rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"x","turnstileToken":"good"}`, token)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("unavailable turnstile = %d body %s", rec.Code, rec.Body.String())
	}

	// Rate limit: 2/min comments.
	router = communityRouter(t, store, WithRateLimiters(ratelimit.New(2, nil), nil))
	for i := 0; i < 2; i++ {
		rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"one more"}`, token)
		if rec.Code != http.StatusCreated {
			t.Fatalf("within limit %d = %d", i, rec.Code)
		}
	}
	rec = doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"over"}`, token)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("over limit = %d body %s", rec.Code, rec.Body.String())
	}
}

func TestTurnstileUnconfiguredSkipsVerification(t *testing.T) {
	store := &stubStore{article: sampleArticleRow("hello")}
	_, token := seedUser(t, store, "g1", "Ada")
	// No verifier is configured (local-development posture): writes proceed
	// with no token at all instead of failing closed.
	router := communityRouter(t, store)
	rec := doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"no widget here"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("comment without verifier = %d body %s", rec.Code, rec.Body.String())
	}
	rec = doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", `{}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("reaction without verifier = %d body %s", rec.Code, rec.Body.String())
	}
}

func TestReactionRateLimit(t *testing.T) {
	store := &stubStore{article: sampleArticleRow("hello")}
	_, token := seedUser(t, store, "g1", "Ada")
	// A small configured limit exercises the same bucket path as the
	// 60/minute reaction default wired in main.
	router := communityRouter(t, store, WithRateLimiters(nil, ratelimit.New(2, nil)))
	for i := 0; i < 2; i++ {
		rec := doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", `{}`, token)
		if rec.Code != http.StatusOK {
			t.Fatalf("reaction %d within limit = %d body %s", i, rec.Code, rec.Body.String())
		}
	}
	rec := doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", `{}`, token)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("over reaction limit = %d body %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("Retry-After = %q, want 60", got)
	}
	// The rejected write changed nothing: still exactly one upvote.
	thread := decode[api.CommentThreadResponse](t, doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", token))
	if thread.ReactionCount != 1 || !thread.ViewerUpvoted {
		t.Fatalf("after rejected write = %+v", thread)
	}
	// A different IP has its own bucket and is unaffected.
	req := httptest.NewRequest(http.MethodPut, "/api/v1/articles/hello/reaction", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	recOther := httptest.NewRecorder()
	router.ServeHTTP(recOther, req)
	if recOther.Code != http.StatusOK {
		t.Fatalf("other-IP reaction = %d body %s", recOther.Code, recOther.Body.String())
	}
}

func TestReactionWithdrawSkipsTurnstile(t *testing.T) {
	store := &stubStore{article: sampleArticleRow("hello")}
	_, token := seedUser(t, store, "g1", "Ada")
	router := communityRouter(t, store, WithTurnstileVerifier(fakeTurnstile{}))

	// Setting an upvote without a token is rejected and stores nothing.
	rec := doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", `{}`, token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("set without token = %d body %s", rec.Code, rec.Body.String())
	}
	thread := decode[api.CommentThreadResponse](t, doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", token))
	if thread.ReactionCount != 0 {
		t.Fatalf("rejected set stored a reaction: %+v", thread)
	}

	// Setting with a good token works.
	rec = doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", `{"turnstileToken":"good"}`, token)
	state := decode[api.ReactionState](t, rec)
	if rec.Code != http.StatusOK || state.Count != 1 || !state.Upvoted {
		t.Fatalf("set with token = %d %+v body %s", rec.Code, state, rec.Body.String())
	}

	// Withdrawing needs no token: deletes are not Turnstile-gated.
	rec = doReq(router, http.MethodDelete, "/api/v1/articles/hello/reaction", `{}`, token)
	state = decode[api.ReactionState](t, rec)
	if rec.Code != http.StatusOK || state.Count != 0 || state.Upvoted {
		t.Fatalf("withdraw without token = %d %+v body %s", rec.Code, state, rec.Body.String())
	}
}

func TestLoginReturnPathCookieBoundAndSanitized(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)

	// A foreign origin passed to login must not be stored as the return
	// path; the sanitised default is stored instead.
	rec := doReq(router, http.MethodGet, "/api/v1/auth/google/login?returnTo=https%3A%2F%2Fevil.example.com", "", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("login status = %d body %s", rec.Code, rec.Body.String())
	}
	var cookies []*http.Cookie
	for _, h := range rec.Header().Values("Set-Cookie") {
		if strings.HasPrefix(h, stateCookieName+"=") || strings.HasPrefix(h, returnCookieName+"=") {
			r := httptest.NewRecorder()
			r.Header().Set("Set-Cookie", h)
			cookies = append(cookies, r.Result().Cookies()...)
		}
	}
	if len(cookies) != 2 {
		t.Fatalf("expected state+return cookies, got %v", rec.Header().Values("Set-Cookie"))
	}
	for _, c := range cookies {
		if c.Name == returnCookieName {
			v, err := url.QueryUnescape(c.Value)
			if err != nil || v != defaultReturnTo {
				t.Fatalf("stored return path = %q (unescaped %q), want %q", c.Value, v, defaultReturnTo)
			}
		}
	}

	// The callback honours only the cookie-bound path and ignores any
	// returnTo query parameter riding along.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=ok&state=test-state&returnTo=https%3A%2F%2Fevil.example.com", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "http://localhost:3000"+defaultReturnTo {
		t.Fatalf("callback = %d loc %q body %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}

	// Protocol-relative values are rejected at login too.
	rec = doReq(router, http.MethodGet, "/api/v1/auth/google/login?returnTo=//evil.example.com", "", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("login (protocol-relative) status = %d", rec.Code)
	}
	for _, h := range rec.Header().Values("Set-Cookie") {
		if strings.HasPrefix(h, returnCookieName+"=") {
			r := httptest.NewRecorder()
			r.Header().Set("Set-Cookie", h)
			for _, c := range r.Result().Cookies() {
				v, err := url.QueryUnescape(c.Value)
				if err != nil || v != defaultReturnTo {
					t.Fatalf("protocol-relative return path stored as %q", c.Value)
				}
			}
		}
	}
}
