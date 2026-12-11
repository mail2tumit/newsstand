# 05: RSS worker ingesting one outlet

**What to build:** Stories arrive on their own from a real outlet feed, with the identity and league rules that keep the feed honest.

Ingestion lives in its own worker binary rather than the request-serving API, so the API stays request-only and each process shuts down independently. The worker has one sync entry point that takes a context and depends on two injected collaborators — a feed fetcher (URL to bytes) and an article store (upsert) — which is also the seam its tests use.

Each feed item is normalised into an article: headline, trimmed summary, source URL, optional image, publication time, GUID and slug. Re-polling a story updates its mutable fields in place — headline, summary, image, league, publication time — while identity and slug stay put, so the feed never fills with copies of the same story and links never break.

League is derived by a small, readable alias map matched against the headline and summary, first match wins, and anything unmatched lands in an explicit catch-all label rather than a blank or a guess.

**Blocked by:** 02 (Articles served from Postgres).

**Status:** resolved

- [x] A worker binary exists, separate from the API server, that runs one sync for a configured outlet.
- [x] After a sync, that outlet's stories appear in the feed through the existing list endpoint with no UI change.
- [x] A second poll of the same feed updates the existing rows instead of inserting duplicates, and changes nothing about the article's identity or slug.
- [x] A re-polled story whose headline, summary, image or publication time changed shows the new values.
- [x] League derivation is deterministic and each article carries exactly one league label, with unmatched stories in the explicit catch-all.
- [x] Items missing a GUID, a link or a title are rejected and reported, not stored with blanks.
- [x] Sync is covered by tests that serve golden feed XML through an injected fetcher and record the upserts requested through an injected store: no network, no database.
- [x] Those tests cover new items, re-polled items updating in place, an empty feed, and an item missing required fields.
- [x] League derivation has its own table-driven tests: alias hits, differing case and whitespace, precedence between two matching aliases, and the no-match catch-all.
- [x] Lint, typecheck, build and Go tests pass, and generated code is up to date.

## Comments

Implemented and verified on 2026-12-10. Go checks: gofmt, go vet ./..., go test ./.... Web checks: pnpm lint:web, pnpm typecheck:web, pnpm build:web. Goose migrations and seeds applied to the local Postgres; sqlc and both OpenAPI generators reproduce cleanly; the built feed, filters, story pages, empty state and not-found state were exercised against the real API on spare ports.
