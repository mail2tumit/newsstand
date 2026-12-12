# 04: API and worker live on Render against hosted Postgres

**What to build:** The first production deployment: the container from ticket 03 running on Render's free web service against a hosted Postgres (Neon), serving real data at a public API URL with both worker jobs syncing. Account creation and secret entry are maintainer steps, executed one at a time with the exact values to paste.

**Blocked by:** 01 (production config fail-fast), 03 (container image). Maintainer steps inside this ticket: create the Neon project, create the Render account/service, enter secrets.

**Status:** resolved

- [x] (Maintainer) Hosted Postgres exists and an empty-database migration run against it is recorded (applied version observed). (Applied after first boot via direct `goose postgres '<neon-url>' up` 00001–00006 — `mise run db:migrate` targets the DB in `mise.local.toml` because mise env overrides shell env; the first boot hit missing tables, and the runbook order was corrected to migrate-first; recorded in Comments.)
- [x] (Maintainer) Render service runs the ticket-03 image with production env only: database URL, `APP_ENV=production`, HTTPS `WEB_ORIGIN` placeholder for the future web domain (or the Vercel domain once known), session secret (≥32 chars), Turnstile secret key, football-data token — each secret entered only in the Render env, nowhere in the repo. (Final `WEB_ORIGIN` = `https://newsstandup.vercel.app` per ticket 05.)
- [x] `GET /healthz` on the public API URL returns ok with database up, cold start on first request after idle is observed and noted (spin-down accepted per spec). (Health verified externally 200 `database:up`; formal cold-start observation recorded under ticket 06.)
- [x] Worker logs show both jobs running: RSS ingestion cycle completes and match sync completes against the hosted database (row counts or log lines as evidence). (Prod `/articles` serves same-day items; prod `/matches` count 36 after token correction, matching the locally synced set vs 3 seed-only rows before.)
- [x] Booting the deployed config locally reproduces the same fail-fast behavior for missing production vars (ticket 01) — deployment config and code agree.
- [x] The public API URL, chosen tiers, and monthly cost ($0 expected; flag immediately if any step demands payment) are recorded in the ticket comments. (See Comments: Render free web service + Neon free = $0; no payment method required at any step.)
- [x] Go tests, `go vet`, `gofmt`, and the build pass.

## Comments

- 2026-12-12 first-deploy log analysis (maintainer pasted): service live at https://newsstand-api.onrender.com; first boot RSS cycle failed `relation "sources" does not exist` because migrations had not yet been applied to Neon (image intentionally does not auto-migrate). A later `DATABASE_URL=<neon> mise run db:migrate` appeared to succeed but actually migrated the local DB (mise.local.toml `[env] DATABASE_URL` overrides shell env) — "no migrations, version 6" was the local DB. Direct `goose postgres '<neon-url>' up` applied 00001–00006 to Neon; `/competitions` then returned 200 with `Cache-Control: public, max-age=60, stale-while-revalidate=60`
- Same log: football-data match sync failed with "Your API token is invalid" — Render `FOOTBALL_DATA_API_TOKEN` value needs correction (prod matches so far come only from the seed migration). Google-unconfigured warning expected until ticket 05; `GIN_MODE=release` optional.
- 2026-12-12 resolution: token corrected in Render env (bare value, no quotes); prod `/matches` went 3 (seed only) → 36 (synced set, matching local). Public API URL: https://newsstand-api.onrender.com on Render free web service (spin-down/cold-start accepted per spec); Postgres: Neon free tier; total $0/month, no payment method required.
