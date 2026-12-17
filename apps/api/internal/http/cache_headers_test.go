package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Pinned Cache-Control values per route class (Slice 4 spec, "Caching"):
// viewer-independent public reads are shared-cacheable for 60s with
// stale-while-revalidate in the web app's 60s rhythm; everything else is
// private and never stored.
const (
	publicCacheControl  = "public, max-age=60, stale-while-revalidate=60"
	privateCacheControl = "private, no-store"
)

func assertCacheControl(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	if got := rec.Header().Get("Cache-Control"); got != want {
		t.Errorf("Cache-Control = %q, want %q (status %d)", got, want, rec.Code)
	}
}

func assertSetCookiePrivate(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Header().Get("Set-Cookie") == "" {
		t.Fatalf("expected a Set-Cookie header, status %d", rec.Code)
	}
	assertCacheControl(t, rec, privateCacheControl)
}

func TestCacheControlPublicRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name  string
		store *stubStore
		path  string
	}{
		{name: "article list", store: &stubStore{}, path: "/api/v1/articles"},
		{name: "article detail", store: &stubStore{article: sampleArticleRow("hello")}, path: "/api/v1/articles/hello"},
		{name: "sources", store: &stubStore{}, path: "/api/v1/sources"},
		{name: "competitions", store: &stubStore{}, path: "/api/v1/competitions"},
		{name: "match list", store: &stubStore{}, path: "/api/v1/matches"},
		{name: "match detail", store: &stubStore{match: sampleGetMatchRow(7)}, path: "/api/v1/matches/7"},
		{name: "teams", store: &stubStore{}, path: "/api/v1/teams"},
		{name: "post list", store: &stubStore{}, path: "/api/v1/posts"},
		{name: "post detail", store: &stubStore{seededPosts: true}, path: "/api/v1/posts/derby-day-a3f9k2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewHandler(tc.store))
			rec := doReq(router, http.MethodGet, tc.path, "", "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
			}
			assertCacheControl(t, rec, publicCacheControl)
		})
	}
}

func TestCacheControlPublicRouteIdenticalAnonymousAndSignedIn(t *testing.T) {
	store := &stubStore{article: sampleArticleRow("hello")}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	anon := doReq(router, http.MethodGet, "/api/v1/articles", "", "")
	if anon.Code != http.StatusOK {
		t.Fatalf("anonymous status = %d", anon.Code)
	}
	signedIn := doReq(router, http.MethodGet, "/api/v1/articles", "", token)
	if signedIn.Code != http.StatusOK {
		t.Fatalf("signed-in status = %d", signedIn.Code)
	}
	assertCacheControl(t, anon, publicCacheControl)
	if got, want := signedIn.Header().Get("Cache-Control"), anon.Header().Get("Cache-Control"); got != want {
		t.Errorf("signed-in Cache-Control = %q, want identical to anonymous %q", got, want)
	}
}

func TestCacheControlViewerAwareThreadsArePrivate(t *testing.T) {
	// Article thread: resolves viewer mine/upvoted state, so never shared.
	store := &stubStore{article: sampleArticleRow("hello")}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	post := doReq(router, http.MethodPost, "/api/v1/articles/hello/comments", `{"body":"hi"}`, token)
	if post.Code != http.StatusCreated {
		t.Fatalf("post status = %d body %s", post.Code, post.Body.String())
	}
	assertCacheControl(t, post, privateCacheControl)

	for _, tc := range []struct {
		name   string
		cookie string
	}{
		{name: "anonymous", cookie: ""},
		{name: "signed-in", cookie: token},
	} {
		t.Run("article thread "+tc.name, func(t *testing.T) {
			rec := doReq(router, http.MethodGet, "/api/v1/articles/hello/comments", "", tc.cookie)
			if rec.Code != http.StatusOK {
				t.Fatalf("thread status = %d body %s", rec.Code, rec.Body.String())
			}
			assertCacheControl(t, rec, privateCacheControl)
		})
	}

	// Match thread: same viewer-aware posture.
	matchStore := &stubStore{match: sampleGetMatchRow(7)}
	matchRouter := communityRouter(t, matchStore)
	_, matchToken := seedUser(t, matchStore, "g1", "Ada")
	for _, tc := range []struct {
		name   string
		cookie string
	}{
		{name: "anonymous", cookie: ""},
		{name: "signed-in", cookie: matchToken},
	} {
		t.Run("match thread "+tc.name, func(t *testing.T) {
			rec := doReq(matchRouter, http.MethodGet, "/api/v1/matches/7/comments", "", tc.cookie)
			if rec.Code != http.StatusOK {
				t.Fatalf("thread status = %d body %s", rec.Code, rec.Body.String())
			}
			assertCacheControl(t, rec, privateCacheControl)
		})
	}
}

func TestCacheControlAuthHealthAndWritesArePrivate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("healthz 200", func(t *testing.T) {
		router := NewRouter(NewHandler(&stubStore{}))
		rec := doReq(router, http.MethodGet, "/api/v1/healthz", "", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
		assertCacheControl(t, rec, privateCacheControl)
	})

	t.Run("healthz degraded", func(t *testing.T) {
		router := NewRouter(NewHandler(&stubStore{pingErr: errors.New("connection refused")}))
		rec := doReq(router, http.MethodGet, "/api/v1/healthz", "", "")
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d", rec.Code)
		}
		assertCacheControl(t, rec, privateCacheControl)
	})

	store := &stubStore{article: sampleArticleRow("hello")}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	t.Run("google login redirects with cookies", func(t *testing.T) {
		rec := doReq(router, http.MethodGet, "/api/v1/auth/google/login?returnTo=/articles/hello", "", "")
		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertSetCookiePrivate(t, rec)
	})

	t.Run("google callback sets session cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=ok&state=test-state", nil)
		req.AddCookie(&http.Cookie{Name: stateCookieName, Value: "test-state"})
		req.AddCookie(&http.Cookie{Name: returnCookieName, Value: "/articles/hello"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertSetCookiePrivate(t, rec)
	})

	t.Run("me signed-in", func(t *testing.T) {
		rec := doReq(router, http.MethodGet, "/api/v1/auth/me", "", token)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertCacheControl(t, rec, privateCacheControl)
	})

	t.Run("me anonymous", func(t *testing.T) {
		rec := doReq(router, http.MethodGet, "/api/v1/auth/me", "", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
		assertCacheControl(t, rec, privateCacheControl)
	})

	t.Run("logout clears session cookie", func(t *testing.T) {
		rec := doReq(router, http.MethodPost, "/api/v1/auth/logout", "", token)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertSetCookiePrivate(t, rec)
	})

	t.Run("set favourite team", func(t *testing.T) {
		rec := doReq(router, http.MethodPut, "/api/v1/me/favorite-team", `{"teamId":null}`, token)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertCacheControl(t, rec, privateCacheControl)
	})

	t.Run("upsert reaction", func(t *testing.T) {
		rec := doReq(router, http.MethodPut, "/api/v1/articles/hello/reaction", "", token)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertCacheControl(t, rec, privateCacheControl)
	})
}

// cacheTestEngine mirrors NewRouter's middleware order (Recovery outside
// cacheControlMiddleware) for handlers the real router does not register:
// a public route that sets a cookie, and a panicking handler.
func cacheTestEngine() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), cacheControlMiddleware())
	return r
}

func TestCacheControlSetCookieOnPublicRouteIsPrivate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("no cookie stays public", func(t *testing.T) {
		r := cacheTestEngine()
		r.GET("/api/v1/articles", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{}) })
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/articles", nil)
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertCacheControl(t, rec, publicCacheControl)
	})

	t.Run("set-cookie forces private", func(t *testing.T) {
		r := cacheTestEngine()
		r.GET("/api/v1/articles", func(c *gin.Context) {
			c.SetCookie("session", "x", 3600, "/", "", false, true)
			c.JSON(http.StatusOK, gin.H{})
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/articles", nil)
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
		}
		assertSetCookiePrivate(t, rec)
	})
}

func TestCacheControlPanicRecoveryIsPrivate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := cacheTestEngine()
	r.GET("/api/v1/articles", func(c *gin.Context) { panic("boom") })
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/articles", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
	}
	assertCacheControl(t, rec, privateCacheControl)
}

func TestCacheControlErrorsAreNeverPublic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		store    *stubStore
		path     string
		wantCode int
	}{
		{name: "articles 500", store: &stubStore{listErr: errors.New("boom")}, path: "/api/v1/articles", wantCode: http.StatusInternalServerError},
		{name: "invalid paging 400", store: &stubStore{}, path: "/api/v1/articles?limit=0", wantCode: http.StatusBadRequest},
		{name: "article 404", store: &stubStore{articleErr: pgx.ErrNoRows}, path: "/api/v1/articles/nope", wantCode: http.StatusNotFound},
		{name: "sources 500", store: &stubStore{sourcesErr: errors.New("boom")}, path: "/api/v1/sources", wantCode: http.StatusInternalServerError},
		{name: "competitions 500", store: &stubStore{competitionsErr: errors.New("boom")}, path: "/api/v1/competitions", wantCode: http.StatusInternalServerError},
		{name: "matches 500", store: &stubStore{matchesErr: errors.New("boom")}, path: "/api/v1/matches", wantCode: http.StatusInternalServerError},
		{name: "post 404", store: &stubStore{}, path: "/api/v1/posts/nope", wantCode: http.StatusNotFound},
		{name: "post invalid paging", store: &stubStore{}, path: "/api/v1/posts?limit=0", wantCode: http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewHandler(tc.store))
			rec := doReq(router, http.MethodGet, tc.path, "", "")
			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			assertCacheControl(t, rec, privateCacheControl)
		})
	}
}
