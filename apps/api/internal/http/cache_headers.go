package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Cache-Control values pinned by the Slice 4 spec ("Caching"). Public,
// viewer-independent reads are shared-cacheable for 60s with
// stale-while-revalidate in the web app's 60-second revalidation rhythm;
// everything else is private and never stored by a shared cache.
const (
	publicCacheControlValue  = "public, max-age=60, stale-while-revalidate=60"
	privateCacheControlValue = "private, no-store"
)

// publicCacheableRoutes are Gin FullPath patterns for the GET reads a
// shared cache may store: articles, sources, competitions, matches, teams,
// and Community posts. Comment threads are deliberately absent — they
// resolve the viewer's mine/upvoted/badge state, so they are never publicly
// cacheable. Posts carry no viewer-specific field, so they are safe here.
var publicCacheableRoutes = map[string]bool{
	"/api/v1/articles":       true,
	"/api/v1/articles/:slug": true,
	"/api/v1/sources":        true,
	"/api/v1/competitions":   true,
	"/api/v1/matches":        true,
	"/api/v1/matches/:id":    true,
	"/api/v1/teams":          true,
	"/api/v1/posts":          true,
	"/api/v1/posts/:slug":    true,
}

// cacheControlMiddleware stamps each response with the Cache-Control
// policy for its route class. The policy is decided at WriteHeader time,
// when the final status code and any Set-Cookie header are known: a
// response is publicly cacheable only when it is a successful GET on a
// viewer-independent route carrying no Set-Cookie. Auth endpoints, the
// health check, all writes, all error responses, viewer-aware thread
// reads, and any Set-Cookie response fall back to private, no-store.
// Classification depends only on the route — never on the viewer — so
// anonymous and signed-in requests to a public route get identical
// headers.
func cacheControlMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		public := c.Request.Method == http.MethodGet && publicCacheableRoutes[c.FullPath()]
		c.Writer = &cacheControlWriter{ResponseWriter: c.Writer, public: public}
		c.Next()
	}
}

// cacheControlWriter applies the Cache-Control policy the first time the
// response header is flushed.
type cacheControlWriter struct {
	gin.ResponseWriter
	public      bool
	wroteHeader bool
}

func (w *cacheControlWriter) apply(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	value := privateCacheControlValue
	if w.public && status < 400 && w.Header().Get("Set-Cookie") == "" {
		value = publicCacheControlValue
	}
	w.Header().Set("Cache-Control", value)
}

func (w *cacheControlWriter) WriteHeader(status int) {
	w.apply(status)
	w.ResponseWriter.WriteHeader(status)
}

func (w *cacheControlWriter) Write(data []byte) (int, error) {
	w.apply(http.StatusOK)
	return w.ResponseWriter.Write(data)
}

func (w *cacheControlWriter) WriteString(s string) (int, error) {
	w.apply(http.StatusOK)
	return w.ResponseWriter.WriteString(s)
}

// WriteHeaderNow flushes headers without an explicit WriteHeader (Gin
// internals and the recovery path may call it); route it through apply
// so the policy is stamped before the flush.
func (w *cacheControlWriter) WriteHeaderNow() {
	if !w.wroteHeader {
		w.apply(w.Status())
	}
	w.ResponseWriter.WriteHeaderNow()
}
