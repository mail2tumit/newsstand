# 03: Story detail served from Postgres

**What to build:** A story page reached by its slug reads the real article, and a dead or mistyped link gets an honest 404 instead of a crash.

The detail endpoint resolves an article and its source attribution by slug. Unknown slugs return not-found rather than an empty page or a server error. The story page is cached on the same bounded window as the feed, still generates its own metadata from the article, and still links out to the original. Slugs are derived from the headline with the outlet as disambiguator and a numeric suffix on collision, and they do not change when a story is re-synced.

**Blocked by:** 02 (Articles served from Postgres).

**Status:** resolved

- [x] The detail endpoint returns the article plus its source attribution for a known slug.
- [x] An unknown slug returns not-found, and the story page renders the not-found state for it.
- [x] The story page reads from the real endpoint, revalidates on the same bounded window as the feed, and its metadata still names the story.
- [x] Slug derivation is covered by tests: a normal headline, a headline that collides with an existing slug, and a collision that needs a numeric suffix.
- [x] Handler tests cover a known slug, an unknown slug, and a malformed slug, asserting status and payload only.
- [x] Slug uniqueness is enforced by the database, not only by application code.
- [x] Lint, typecheck, build and Go tests pass.

## Comments

Implemented and verified on 2026-12-10. Go checks: gofmt, go vet ./..., go test ./.... Web checks: pnpm lint:web, pnpm typecheck:web, pnpm build:web. Goose migrations and seeds applied to the local Postgres; sqlc and both OpenAPI generators reproduce cleanly; the built feed, filters, story pages, empty state and not-found state were exercised against the real API on spare ports. Note: Next.js streams dynamic route responses, so the unknown-story page renders the not-found UI with a 200 status and a noindex tag; the API endpoint itself returns 404.
