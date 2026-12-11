# 02: Articles served from Postgres

**What to build:** The feed reads real rows from the database instead of the mock, with the schema and identity rules the rest of the slice depends on.

Two tables exist: sources (the configured outlets) and articles, where an article is attributed to exactly one source and its identity is `(source_id, guid)` under a unique constraint, because a feed's GUID is only stable within that feed. The source URL is stored and required for linking out, but is not the identity. Articles also carry title, a summary trimmed to roughly 300 characters, an optional image URL, a publication timestamp, a league label and a slug that is unique across articles. A handful of rows are seeded so the page has something real to show.

The list endpoint now reads from the database, newest-first by original publication time with a stable tiebreak so paging never repeats or skips a story, and the feed and story pages are cached with a 60-second revalidation window so reader traffic never lands on Postgres. The feed UI drops the mock and reads the real endpoint.

**Blocked by:** 01 (Feed and story pages on typed mock data).

**Status:** resolved

- [x] A migration creates sources and articles with the unique `(source_id, guid)` constraint, a required source URL, a unique slug, and foreign key from article to source.
- [x] Generated type-safe queries exist for listing articles ordered by publication time with a stable tiebreak, and for reading one article with its source attribution.
- [x] Applying the migration to a clean database and generating queries both reproduce without manual edits.
- [x] The list endpoint returns articles from the database honouring `limit` and `offset`, with a default page size of 20 and a hard cap of 100.
- [x] The list response tells the caller whether further pages exist.
- [x] Seeded data lets a fresh clone see a populated feed after migrating, with no ingestion run.
- [x] The feed and story pages read from the real endpoint rather than the mock dataset, and the mock is removed.
- [x] Both pages revalidate on a 60-second window rather than fetching on every request.
- [x] Handler tests drive the router with a fake article store and assert status, payload shape, the default and capped page size, and out-of-range offsets; they assert external behaviour only.
- [x] Lint, typecheck, build and Go tests pass, and the generated Go and TypeScript code is up to date.

## Comments

Implemented and verified on 2026-12-10. Go checks: gofmt, go vet ./..., go test ./.... Web checks: pnpm lint:web, pnpm typecheck:web, pnpm build:web. Goose migrations and seeds applied to the local Postgres; sqlc and both OpenAPI generators reproduce cleanly; the built feed, filters, story pages, empty state and not-found state were exercised against the real API on spare ports.
