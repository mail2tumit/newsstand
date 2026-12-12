# 02: Cache-Control headers by route class

**What to build:** The API's read path declares correct shared-cache behavior per route class: viewer-independent public reads are cacheable in rhythm with the web app's 60-second revalidation, while anything viewer-aware, authenticated, written, or erroring can never be stored by a shared cache.

**Blocked by:** none.

**Status:** ready-for-agent

- [x] Article, competition, team, and match list/detail GET responses carry `Cache-Control: public, max-age=60` with stale-while-revalidate (exact values pinned by tests).
- [x] Comment thread and reaction-state GET responses (which resolve viewer `mine`/upvoted/badge state) are never publicly cacheable (`private, no-store` or equivalent).
- [x] Auth endpoints, `GET /auth/me`, all writes, health check, and error responses carry no public cache directives.
- [x] No response carrying `Set-Cookie` is publicly cacheable.
- [x] Anonymous and signed-in requests to the same public route receive identical cache headers (no personalized caching), and the web app's ISR posture for community islands is untouched.
- [x] HTTP-seam tests assert headers per route class with the fake store (no network, no database), following prior cookie-attribute test patterns.
- [x] Go tests, `go vet`, `gofmt`, and the build pass.

## Comments
