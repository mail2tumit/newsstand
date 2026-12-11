# 01: Feed and story pages on typed mock data

**What to build:** The public news feed exists as a real, navigable site before any ingestion work, so the App Router patterns are learned without backend pressure.

The API contract gains the article list and article detail paths (list: repeatable `league` and `source` filters, `limit`/`offset` paging; detail: lookup by slug). A typed mock dataset matching that contract drives the UI. A reader opening the feed sees the newest stories across outlets, each with headline, summary, outlet, league, publication time and a thumbnail when one exists. Selecting a story opens its own page with the full stored summary, its outlet and original publication time, and a clear link to the original article. Filters are visible as URL state, and loading, empty, error and not-found states all exist as deliberate states rather than crashes.

This is Part A: no database, no ingestion, no real API. It ends at a hands-on pause before the data becomes real.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] The OpenAPI contract describes a list endpoint with `league`, `source`, `limit` (default 20, capped at 100) and `offset`, and a detail endpoint keyed by slug, and generated Go and TypeScript types reflect both.
- [x] A typed mock dataset satisfies the generated article types, covering multiple outlets and multiple leagues, including a story with no image.
- [x] The feed page lists stories newest-first, each showing headline, summary, outlet, league, publication time and thumbnail when present, and reads correctly with no image.
- [x] The feed is a Server Component: the HTML contains the stories without waiting on client JavaScript.
- [x] The story page renders headline, full summary, outlet, original publication time and an outbound link to the original article.
- [x] League and outlet filters are expressed in the URL, are visible to the reader, and can each be removed individually.
- [x] A loading state, an empty state for "no stories match", a recoverable error state with retry, and a not-found page for an unknown story slug all render deliberately.
- [x] The feed and story pages reflow to a single column on a narrow viewport and present the feed as a list with meaningful headings and link text.
- [x] The story page sets its own title, description and canonical metadata from the article.
- [x] Lint, typecheck and build pass, and the generated types match the contract with no drift.

## Comments

Implemented and verified on 2026-12-10. Go checks: gofmt, go vet ./..., go test ./.... Web checks: pnpm lint:web, pnpm typecheck:web, pnpm build:web. Goose migrations and seeds applied to the local Postgres; sqlc and both OpenAPI generators reproduce cleanly; the built feed, filters, story pages, empty state and not-found state were exercised against the real API on spare ports.

Implemented and verified on 2026-12-10. Go checks: gofmt, go vet ./..., go test ./.... Web checks: pnpm lint:web, pnpm typecheck:web, pnpm build:web. Goose migrations and seeds applied to the local Postgres; sqlc and both OpenAPI generators reproduce cleanly; the built feed, filters, story pages, empty state and not-found state were exercised against the real API on spare ports. The Part A mock dataset was superseded and removed when the feed moved to the real endpoint, so the final state has no mock.
