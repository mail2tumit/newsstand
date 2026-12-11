# 04: League and outlet filters with paging

**What to build:** A reader can narrow the feed to one competition, one outlet, or both, keep paging without losing those choices, and always understand why the feed looks the way it does.

Filters are URL state rather than client state: league and outlet selections are query parameters read on the server, so a bookmarked or shared filtered feed comes back the same. Both filters accept repeated values and compose. The active filters are visible as removable chips, and removing all of them returns the unfiltered feed.

Paging continues past the first page while preserving the active filters, and the feed states plainly when there is nothing newer rather than offering an endless "load more". When no stories match the current filters, the empty state says so — distinct from the "backend is down" error state.

**Blocked by:** 02 (Articles served from Postgres).

**Status:** resolved

- [x] A league filter narrows the feed to that league, and an unknown league value yields the no-match empty state rather than an error.
- [x] An outlet filter narrows the feed to that source, and both filters applied together return the intersection.
- [x] Each filter value is repeatable, and repeated values broaden rather than narrow the result set.
- [x] Active filters are visible as chips, each removable on its own, and clearing them restores the unfiltered feed.
- [x] A filtered feed survives a page reload and can be shared as a link.
- [x] Load-more appends the next page while preserving filters, and the end of the feed is stated explicitly instead of pageable forever.
- [x] Paging over a filtered feed neither repeats nor skips an article across page boundaries.
- [x] The no-match empty state and the error state are distinct and both remain reachable.
- [x] Handler tests assert filtering by league, by source, by both, repeated values, and paging boundaries; external behaviour only.
- [x] Lint, typecheck, build and Go tests pass.

## Comments

Implemented and verified on 2026-12-10. Go checks: gofmt, go vet ./..., go test ./.... Web checks: pnpm lint:web, pnpm typecheck:web, pnpm build:web. Goose migrations and seeds applied to the local Postgres; sqlc and both OpenAPI generators reproduce cleanly; the built feed, filters, story pages, empty state and not-found state were exercised against the real API on spare ports.
