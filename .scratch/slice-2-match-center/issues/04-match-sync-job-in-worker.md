# 04: Match sync job in the worker

**What to build:** A match sync that runs beside RSS ingestion in the existing worker, upserting competitions, teams, and matches from the provider without disturbing the news job.

The sync takes the provider client and a store as interfaces, mirroring the RSS seam, and one run does: fetch the configured competitions, upsert them, then for each competition fetch its matches in the configured date window and upsert those along with any teams they reference. Upserts update mutable fields by provider ID and never delete rows the provider stopped sending. A failed competition fetch is logged with the competition and the run continues; a total failure is reported as a failed run.

The job has its own interval and context. When `FOOTBALL_DATA_API_TOKEN` is unset the job is disabled with a log line and the worker still runs RSS ingestion. Shutdown stays bounded across both jobs. The request budget stays inside the free tier: one competitions request per run, one matches request per competition per run, a default interval of fifteen minutes, and at most eight configured competition codes, since the worker syncs immediately at startup and a run's requests arrive as a burst under the ten-a-minute cap.

Tests use fixture JSON and a recording store to assert the upserts requested, that a failing competition does not stop the rest, that a missing token disables the job, and that cancellation returns promptly. No network, no token, no database.

**Blocked by:** 01 (schema and read API), 03 (provider client).

**Status:** resolved

- [x] The sync entry point takes a context, a provider interface, and a store interface, and performs competitions then matches in one run.
- [x] Competitions, teams, and matches are upserted by provider ID; repeated runs update in place and never duplicate rows.
- [x] Rows absent from a provider response are left intact rather than deleted.
- [x] A failing competition fetch is logged and skipped while the remaining competitions still sync.
- [x] A run with every request failing is reported as failed without panicking.
- [x] The job runs on its own interval alongside RSS ingestion, and one job's failure does not stop the other.
- [x] An unset `FOOTBALL_DATA_API_TOKEN` disables the match job with a clear log line while RSS ingestion continues.
- [x] Shutdown remains bounded and both jobs return promptly on cancellation.
- [x] Worker-only configuration carries the token, interval, configured competition codes (at most eight, with the cap stated where they are documented), and the match date window; `.env.example` holds the non-secret defaults.
- [x] Provider statuses map to the stored five-value enum per the spec's mapping, and a test covers a status the enum does not name directly.
- [x] Tests use fixtures and a recording store to cover the upserts requested, per-competition isolation, the request count per run, the disabled-without-token path, and cancellation.
- [x] Go tests, `go vet`, `gofmt`, and the build pass.

## Comments

Implemented match sync job in worker with independent interval/context, worker-only config (token, interval, codes, date window), disabled-without-token path with clear log line, bounded shutdown, and full test coverage using fixtures and recording store.