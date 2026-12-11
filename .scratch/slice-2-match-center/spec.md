# Slice 2 — Match Center

Status: ready-for-agent
Created: 2026-12-11
Roadmap: `docs/learning-plan.md` → Slice 2

## Problem Statement

A football fan who has read the feed still opens three other apps to answer the question the feed cannot: who plays whom, when, and what happened. Newsstand stores articles, not fixtures, so it can tell you a club signed a striker but not that the club plays on Saturday.

The data has to come from somewhere authoritative, and the obvious source — `football-data.org`'s free tier — is rate-limited and requires a token that must never reach the browser. Calling it from the page would expose the key, exceed the quota, and make every reader wait on a third party.

The maintainer's problem is the learning goal: this slice is the vehicle for treating an external, rate-limited API as a mirrored dataset in Postgres — synced by a worker, served entirely from our own tables.

## Solution

A Match Center page that is real from end to end.

The fan visits `/matches` and sees recent results followed by upcoming fixtures in kick-off order, over a window running three days back to fourteen days ahead, each showing the competition, both teams, kick-off time in the reader's timezone, and the score once a match has finished. A competition filter narrows the list to one league. Selecting a match opens `/matches/[id]`, showing the same details with competition and team context, and a link back to the Match Center.

Behind it, the existing worker gains a second, independent job that polls `football-data.org` on its own schedule, upserts competitions, teams, and matches by their provider IDs, and never deletes rows the provider has stopped sending. The API token lives only in the worker's environment; the read API and the web app never see it. Reader traffic is served by our endpoints with the same 60-second revalidation as the feed.

## User Stories

1. As a football fan, I want to see upcoming fixtures across the competitions Newsstand covers, so that I know what is on next.
2. As a football fan, I want to see recent results with their scores, so that I can catch up without opening another app.
3. As a football fan, I want each fixture to show both teams, the competition and the kick-off time, so that I can decide whether to care.
4. As a football fan, I want kick-off times shown in my own timezone, so that "15:00" means my 15:00.
5. As a football fan, I want to filter the Match Center to one competition, so that I don't scroll past leagues I don't follow.
6. As a football fan, I want my competition filter reflected in the URL, so that I can bookmark it.
7. As a football fan, I want to open a match's own page, so that I can see its details without scanning the list.
8. As a football fan, I want a clear way back to the Match Center and the news feed, so that I can move between them.
9. As a football fan, I want an honest empty state before any sync has run, so that the page does not look broken.
10. As a football fan, I want a recoverable error state, so that a backend hiccup does not dead-end me.
11. As a football fan, I want a not-found page for a mistyped match link, so that I get a real answer rather than a crash.
12. As a football fan on a phone, I want the Match Center to reflow to one column, so that it is readable on the go.
13. As a football fan using a screen reader, I want fixtures presented as a list with match-specific link text, so that I can navigate without guesswork.
14. As the maintainer, I want the provider token to exist only in the worker, so that a browser bundle can never leak it.
15. As the maintainer, I want competitions, teams, and matches stored in Postgres keyed by provider ID, so that repeated polls update in place instead of duplicating.
16. As the maintainer, I want one provider request failure to be reported and skipped rather than aborting the sync, so that a flaky upstream does not blank the Match Center.
17. As the maintainer, I want sync to respect the free tier's request budget, so that the token is not throttled or blocked.
18. As the maintainer, I want the sync job to shut down cleanly on a signal, so that a deploy does not leave half-applied work.
19. As the maintainer, I want the provider client testable against recorded fixtures, so that CI needs no network and no token.
20. As the maintainer, I want the match API contract generated from OpenAPI on both sides, so that the UI and server cannot drift.
21. As the maintainer, I want the existing news feed, health check, and RSS worker to keep working unchanged, so that earlier slices do not regress.

## Implementation Decisions

### Scope

- Competitions, teams, and matches only. **Standings are out of scope** for this pass: the free tier exposes them, but a standings table, its recalculation rules, and a table UI are a slice of their own. The roadmap mentions standings; this spec deliberately defers them.
- The Match Center shows fixtures and results. It does not show line-ups, events, or statistics.

### Data model

- Three tables: `competitions`, `teams`, `matches`.
- Every row carries the provider's numeric ID under a unique constraint; that ID is the identity, not a derived slug.
- `matches` references one competition and two teams (home, away) and stores kick-off time, status (`scheduled`, `live`, `finished`, `postponed`, `cancelled`), and nullable scores.
- `competitions` stores the provider code (e.g. `PL`), name, and emblem URL; `teams` stores name, short name, crest URL, and the club colours the provider supplies.
- Upserts update mutable fields (names, crests, kick-off, status, scores) and never rewrite identity. Rows absent from a response are left alone rather than deleted: a provider hiccup must not empty the page.
- Read queries filter by competition code and by a time window, ordered by kick-off then ID so a fixed dataset pages deterministically. The Match Center asks for `now - 3 days` to `now + 14 days`, so page one opens on recent results and runs into upcoming fixtures. Offset paging over a table the sync can insert into may still shift between page requests; that drift is accepted for this slice.
- Provider statuses map onto the stored five: `SCHEDULED`/`TIMED` to `scheduled`, `IN_PLAY`/`PAUSED` to `live`, `FINISHED`/`AWARDED` to `finished`, `SUSPENDED`/`POSTPONED` to `postponed`, and `CANCELLED` to `cancelled`. The raw provider status is not stored.

### Provider integration

- One small client around `https://api.football-data.org/v4`, with an injected `*http.Client`, a per-request timeout, and the token supplied by configuration.
- The client exposes only what the sync needs: competitions, and matches for a competition within a date window.
- The sync engine takes the client and a store as interfaces, mirroring the RSS sync seam, so tests use fixtures and a recording store. No network, no token, no database in tests.
- Request budget: the free tier allows ten requests per minute. The sync issues one competitions request and one matches request per competition per run, and the worker's match interval is set well above that (default 15 minutes), with competitions synced at most once per run. Because the worker syncs immediately at startup, a run's requests arrive as a burst: at most eight competitions are configured (1 + 8 = 9 requests), leaving headroom under the ten-a-minute cap for a restart.
- A failed competition fetch is logged and skipped; the run continues. A total failure is reported as a failed run, not a panic.

### Worker

- The match sync is a separate job in the existing worker process with its own interval and its own context, not a rewrite of the RSS job. Either job failing does not stop the other.
- The token is read from `FOOTBALL_DATA_API_TOKEN` into worker-only settings, not the shared `Config` the API server loads, so "the token exists only in the worker" is true of the code and not only of process environments. When it is absent, the match job is disabled with a log line rather than crashing the worker, so a clone without a token can still run RSS ingestion.
- Shutdown remains bounded and shared across both jobs.

### Contract and read path

- The OpenAPI contract gains `GET /api/v1/competitions`, `GET /api/v1/matches` (filters: `competition` by provider code such as `PL`, `from`, `to`, `status`, `limit`, `offset`), and `GET /api/v1/matches/{id}`. `from` and `to` are dates; an absent value leaves that side of the window unbounded, and the API invents no default window. The Match Center always sends both bounds.
- The Match Center pages are Server Components reading those endpoints with the same 60-second revalidation as the feed. The token is never part of the contract.
- `/matches` and `/matches/[id]` plus a nav link shared with the news feed.

### Testing seams

- **HTTP seam**: handler tests with a fake match store, asserting status, payload shape, filter and paging bounds.
- **Sync seam**: sync tests with fixture JSON and a recording store, asserting which upserts were requested, that one failing competition does not stop the rest, and that a missing token disables the job.
- **Provider client**: request shape and error mapping tested against an `httptest` server; no live calls.
- No UI test framework and no Postgres integration test, matching Slice 1.

## Out of Scope

- Standings tables and UI, top scorers, line-ups, match events, live minute-by-minute updates.
- Team pages and competition pages of their own; teams and competitions appear only as context on matches.
- Accounts, comments, reactions (Slice 3).
- Push or websocket updates; the Match Center is cached and polled by the worker only.
- Per-user favourite clubs and personalisation.
- Deployment, CDN, and observability beyond worker logs (Slice 4).
- Backfilling historical seasons beyond the window the provider returns for the configured competitions.

## Further Notes

- Blocks on credentials: the sync can be implemented and tested against fixtures, but verifying it end to end needs a `football-data.org` free-tier token in `.env` as `FOOTBALL_DATA_API_TOKEN`.
- The free tier covers a limited set of competitions; the configured competition codes are a small, explicit list rather than "everything the provider offers", capped at eight so one startup run stays under the ten-a-minute burst limit.
- Timezone display is a presentation concern: store UTC, render a labelled UTC fallback on the server, and let a small client `<time>` component reformat it with `Intl.DateTimeFormat` once hydrated. A Server Component cannot see the browser's timezone, so the reader's own time is only available after hydration; shipping a date library is still out of scope.
- The seed rows carry the real provider IDs for the competitions, teams, and fixtures they insert, with kick-offs relative to `NOW()` and statuses consistent with those offsets. Otherwise the first sync would insert duplicate entities beside the seeds, and "upcoming" would silently become past.
- Part A of Slice 1 built the UI against typed mock data, then swapped in the API. This slice skips the mock pass: the contract plus seeded rows perform the same job, and the App Router lessons are already learned.
- Slice 1's League label remains a plain label on articles. Reconciling it with the `competitions` table is deliberately not part of this slice; doing both at once would blur the read-path lessons.
