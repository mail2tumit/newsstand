# 06: Multi-outlet ingestion, isolation and shutdown

**What to build:** The feed is fed by every configured outlet on a schedule, and one bad outlet cannot take the others down.

All the configured sources are seeded, and the worker polls them on a fixed ten-minute interval, with one sync at startup so a fresh start does not wait for the first tick. Per-feed failure is isolated: a fetch error, a timeout or malformed XML is logged with the source it came from and the run continues with the remaining feeds. A run in which every feed fails is reported as a failed run rather than a silent no-op.

Shutdown is clean: a termination signal cancels the context, in-flight work stops without leaving a half-applied run, and the process exits within a bounded timeout.

**Blocked by:** 05 (RSS worker ingesting one outlet).

**Status:** resolved

- [x] Every configured outlet is seeded, and each appears in the feed's outlet filter.
- [x] The worker polls on a ten-minute interval and runs one sync at startup.
- [x] One outlet failing to fetch does not prevent the remaining outlets from being ingested in the same run.
- [x] Malformed XML from one outlet is logged with its source and skipped, leaving previously stored stories untouched.
- [x] A run where every feed fails is reported as a failure rather than passing silently.
- [x] Sync tests cover one feed failing while others succeed, and a fully failing run.
- [x] A termination signal stops the worker and the process exits within a bounded timeout, without a partially applied run.
- [x] Stored stories from a healthy outlet remain readable in the feed while another outlet is failing.
- [x] Lint, typecheck, build and Go tests pass.

## Comments

Implemented and verified on 2026-12-10. Go checks: gofmt, go vet ./..., go test ./.... Web checks: pnpm lint:web, pnpm typecheck:web, pnpm build:web. Goose migrations and seeds applied to the local Postgres; sqlc and both OpenAPI generators reproduce cleanly; the built feed, filters, story pages, empty state and not-found state were exercised against the real API on spare ports. The worker now runs its polling loop in its own goroutine and waits at most five seconds for an interrupted run to unwind after SIGINT or SIGTERM.
