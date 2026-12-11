# Slice 1 — News Feed

Status: ready-for-agent
Created: 2026-12-10
Roadmap: `docs/learning-plan.md` → Slice 1

## Problem Statement

Newsstand today only proves its plumbing: a football fan who opens the site sees a health-check panel and a list of future milestones. There is no news to read, nothing to filter, and no way to reach any article.

The fan's actual problem is scatter: football coverage is spread across BBC Sport, ESPN, and the Guardian, each with its own layout, its own idea of what a "Premier League" story is, and no shared filtering. The fan wants one place that shows what is new across those outlets, narrowed to the competition they follow, and that opens the original story with one click. Today they must visit three sites, ignore three different layouts, and mentally deduplicate the same transfer rumour told three ways.

The maintainer's problem is adjacent: this slice is the learning vehicle for Next.js App Router (Server Components, dynamic routes, ISR, metadata) and for the Go side of ingestion (migrations, generated type-safe queries, a background worker). Building it wrong teaches the wrong lessons, so the shape matters as much as the shipped feature.

## Solution

A news feed that is real from end to end.

The fan lands on `/articles` and sees the newest stories across all configured outlets, newest first, each showing its headline, a short summary, its outlet, its league, its publication time, and a thumbnail when the outlet provides one. A league filter narrows the feed to one competition; a second filter narrows by outlet. Paging continues past the first page without losing the active filters. Selecting a story opens `/articles/[slug]`, which shows the full stored headline and summary, the outlet and original publication time, and a prominent link to the original article on the outlet's site.

Behind it, a worker polls the configured RSS feeds on a schedule, normalises each item into an Article with a stable identity, tags it with a League, and upserts it so repeated polls never duplicate rows. Re-fetching a story updates its mutable fields instead of creating a second copy. A single outlet being down or serving malformed XML degrades to "that outlet is stale" rather than failing the run.

The site itself is statically cached: readers see a feed at most a minute stale, and the database is protected from reader traffic entirely.

## User Stories

1. As a football fan, I want to see the newest stories across all outlets on one feed, so that I don't have to check three sites.
2. As a football fan, I want the feed ordered newest-first by original publication time, so that "new" means new to the story, not new to my database.
3. As a football fan, I want each story to show its headline, summary, outlet name, league, and publication time, so that I can decide whether to click without opening it.
4. As a football fan, I want a thumbnail when the outlet provides one, so that the feed is scannable.
5. As a football fan, I want the feed to still look right when an outlet supplies no image, so that layout doesn't break or reserve dead space.
6. As a football fan, I want to filter the feed to a single league, so that I don't read Championship news when I follow the Premier League.
7. As a football fan, I want to filter the feed by outlet, so that I can follow only the coverage I trust.
8. As a football fan, I want to combine a league filter and an outlet filter, so that "BBC on the Champions League" is one view.
9. As a football fan, I want my active filters visible and individually removable, so that I always know why the feed looks empty or short.
10. As a football fan, I want filters reflected in the page URL, so that I can bookmark or share "Premier League on ESPN" and come back to it.
11. As a football fan, I want to load more stories beyond the first page without losing my filters, so that I can keep reading past the fold.
12. As a football fan, I want to be told when there is nothing newer rather than paging forever, so that the end of the feed is honest.
13. As a football fan, I want to open a story's own page, so that I can read the summary in full and see where it came from.
14. As a football fan, I want a clear link to the original article, so that I can read the full piece at the outlet that produced it.
15. As a football fan, I want each story page to state its outlet and original publication time, so that I can judge how fresh and whose account it is.
16. As a football fan, I want a story page to be shareable by link, so that sending a story to a friend works.
17. As a football fan, I want page titles and link previews that name the story, so that shared links look like a news link rather than a bare URL.
18. As a football fan, I want to reach a story page directly without visiting the feed first, so that links from outside the app work.
19. As a football fan, I want an obvious way back to the feed from a story page, so that I can keep browsing.
20. As a football fan, I want a loading state while the feed renders, so that a slow first paint doesn't look broken.
21. As a football fan, I want a friendly empty state that says no stories match my filters, so that I don't think the site is down.
22. As a football fan, I want a recoverable error state with a retry, so that a backend hiccup doesn't dead-end me.
23. As a football fan, I want a "story not found" page for dead or mistyped links, so that I get a real 404 instead of a crash.
24. As a football fan on a phone, I want the feed and story pages to reflow to one column, so that reading on mobile is comfortable.
25. As a football fan using a screen reader, I want the feed presented as a list with meaningful headings and link text, so that I can navigate it.
26. As a football fan, I want the feed to be server-rendered with real content, so that it works without waiting on client JavaScript.
27. As a football fan, I want the feed to refresh on its own within about a minute of new stories arriving, so that I don't have to reload to see updates.
28. As the maintainer, I want a scheduled worker to pull each configured RSS feed, so that ingestion is independent of reader traffic.
29. As the maintainer, I want a re-polled story to update in place rather than duplicate, so that the feed doesn't fill with copies of the same story.
30. As the maintainer, I want a story to keep one stable identity across polls, so that links and slugs don't change as the feed re-syncs.
31. As the maintainer, I want each story tagged with a league by a deterministic rule I can read and test, so that filtering is explainable.
32. As the maintainer, I want stories whose league can't be determined to fall into an explicit catch-all, so that filtering never hides them silently.
33. As the maintainer, I want one failing or malformed outlet to be reported and skipped, so that a single bad feed doesn't stop the run.
34. As the maintainer, I want the worker to shut down cleanly on a signal, so that restarts don't leave in-flight work half-applied.
35. As the maintainer, I want the feed and story pages cached with a bounded revalidation window, so that reader traffic never lands on Postgres.
36. As the maintainer, I want the article API contract to be the single source of types on both sides, so that the UI and the server cannot drift.
37. As the maintainer, I want feed ingestion testable without network or a database, so that CI stays fast and deterministic.
38. As the maintainer, I want the migration, generated queries, and generated types to be reproducible from scratch, so that a fresh clone can build the slice.
39. As the maintainer, I want a typed mock of the article contract for the first pass, so that I can learn the App Router UI without backend pressure.
40. As the maintainer, I want the slice to keep the existing health check working, so that earlier learning and CI checks don't regress.

## Implementation Decisions

### Domain language

- **Article** — the stored representation of one news item from one outlet: headline, summary, outlet, publication time, optional image, league, source URL, and a stable identity. An Article is metadata and a pointer to the original; it is not the outlet's content.
- **Source** — a configured outlet feed, identified by name and feed URL. Stories are attributed to a Source, and Source is what the outlet filter filters on.
- **League** — the competition an Article is about, stored as a plain label for this slice. It is deliberately *not* a first-class entity yet: Slice 2 introduces competitions with their own table and ownership, at which point this label is reconciled rather than duplicated. Until then, League means "a filterable label, derived by rule".
- **Unclassified stories** fall into an explicit catch-all league label rather than being dropped or mislabelled.

A root `CONTEXT.md` records these terms; it carries no implementation detail.

### Scope and order

- Two passes. **Part A**: contract extension, typed mock data, and the full feed + story UI against the mock. **Part B**: migrations, generated queries, RSS worker, and swapping the mock for real data. Part A ends at a hands-on pause before Part B begins.
- Part A installing `shadcn/ui` is limited to the handful of primitives the feed actually uses.

### Contract

- The existing OpenAPI contract gains a list endpoint (`GET /api/v1/articles`) and a detail endpoint (`GET /api/v1/articles/{slug}`); the health endpoint is unchanged.
- List endpoint query parameters: `league` (repeatable), `source` (repeatable), `limit` (default 20, capped at 100), `offset` (default 0).
- List response carries the page of articles plus enough metadata for the client to know whether more exist; detail response is the article plus its source attribution.
- Type generation stays the current mechanism on both sides: Go server interface and models, TypeScript types. No hand-written duplicate of an article type.

### Data model

- Two tables: `sources` and `articles`. `sources` holds the configured outlets; `articles` references one.
- Article identity is `(source_id, guid)` under a unique constraint, because a feed's GUID is only stable within that feed. The source URL is stored and required, for linking out; it is not the identity key.
- Stored article fields: title, summary (trimmed to roughly 300 characters), source URL, optional image URL, published timestamp, GUID, league label, and a slug unique across articles.
- Slugs are derived from the title with the source as disambiguator, falling back to a numeric suffix on collision. Slugs must not change on re-sync.
- Re-sync is an upsert: mutable fields (title, summary, image, league, publication time) update; identity and slug do not.
- Feed ordering is by original publication time, newest first, with a stable tiebreak so paging never repeats or skips an Article.

### League derivation

- A small, readable league alias map is matched against the item's title and summary (e.g. "Premier League"/"EPL" → one label). First match wins; no match yields the catch-all label. The rule is deterministic and unit-testable.

### Ingestion

- Ingestion lives in its own worker binary, not in the request-serving API process, so the API remains request-only and each process shuts down independently.
- The worker polls on a fixed interval (ten minutes for this slice) and also runs one sync at startup.
- Sync is one entry point that takes a context and depends on two injected collaborators: a feed fetcher (URL → bytes) and an article store (upsert). This is the seam the tests use.
- Per-feed failure is isolated: a fetch or parse error is logged with the source and the run continues with the remaining feeds.
- Graceful shutdown via context cancellation, with a bounded shutdown timeout.

### Read path

- The feed and story pages are Server Components. List and detail fetches use ISR with a 60-second revalidation window, so the database is shielded from reader traffic and staleness is bounded and observable.
- Story pages generate their own metadata (title, description, canonical) from the Article.
- Filters are URL state, not client state: league and source selections are query parameters read on the server.
- Loading, empty, error, and not-found states are first-class routes/states, not incidental rendering.

### Testing seams

- **HTTP seam (existing, extended)**: handlers are exercised through the router with a fake article store, asserting status, body shape, filtering, and pagination bounds. External behaviour only.
- **Sync seam (new)**: the sync entry point is exercised with a fake fetcher serving golden feed XML and a recording store, asserting the upserts requested, duplicate handling, malformed-feed isolation, and partial failure. No network, no database.
- **No UI test framework** in this slice: lint, typecheck against generated types, and build are the UI checks. No Postgres integration test in this slice; migration and query generation are verified by running them.

## Testing Decisions

- A good test asserts what a caller or a feed consumer can observe: HTTP status and payload, error surfacing, which writes were requested. It does not assert private helpers, SQL text, or internal call ordering.
- Modules covered: article HTTP handlers (list, detail, invalid parameters, not-found), league derivation (alias hits, case/whitespace, no-match catch-all, precedence), and the RSS sync entry point (new items, re-polled items updating in place, malformed XML, one feed failing while others succeed, empty feed).
- Prior art: `internal/http/handler_test.go` already tests through the Gin router with an injected dependency, using `httptest` and table-driven cases. New handler tests follow that shape; sync tests adopt the same dependency-injection and table-driven style, with fixture files for feed XML.
- Time-dependent behaviour (publication ordering, sync interval) is tested with an injected clock rather than sleeping.

## Out of Scope

- Comments, reactions, accounts, and login (Slice 3).
- Matches, standings, and any competition/team entities or their APIs (Slice 2). League is a label here, not an entity.
- Full-text article storage, scraping outlet pages, or rendering outlet content inline.
- Cross-source duplicate suppression: the same story from two outlets remains two Articles in this slice.
- Search, relevance ranking, personalisation, and per-club filtering.
- Cursor pagination; offset/limit is sufficient without ranking.
- Push/live updates, web sockets, or client-side polling for new stories.
- Feed discovery or per-source admin UI: sources are seeded by migration/config.
- Production deployment, CDN configuration, and observability beyond worker logs (Slice 4).
- Dark mode polish, design system beyond the primitives the feed uses, and any UI test framework.

## Further Notes

- Roadmap context: `docs/learning-plan.md` Split A/B is the learning rhythm; this spec's two passes mirror it so each mechanism can be inspected before the next is layered on.
- The decisions above record the *recommended* answers from the design interview for Slice 1. They were not individually ratified by the maintainer before this spec was written; treat the ones that would be expensive to reverse — article identity `(source_id, guid)`, separate worker binary, ISR at 60 seconds, league as label rather than entity — as the first things to challenge when implementation starts.
- The interview raised but did not settle: the exact column types and indexes, the mock dataset's shape for Part A, and how the outlet filter and league filter compose in the UI when both are active. These belong to implementation planning, not to this spec.
- Tracker note: this repo uses local markdown issues under `.scratch/`, because `gh` is not installed in the development environment.
