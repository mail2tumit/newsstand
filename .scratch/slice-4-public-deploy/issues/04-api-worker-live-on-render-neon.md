# 04: API and worker live on Render against hosted Postgres

**What to build:** The first production deployment: the container from ticket 03 running on Render's free web service against a hosted Postgres (Neon), serving real data at a public API URL with both worker jobs syncing. Account creation and secret entry are maintainer steps, executed one at a time with the exact values to paste.

**Blocked by:** 01 (production config fail-fast), 03 (container image). Maintainer steps inside this ticket: create the Neon project, create the Render account/service, enter secrets.

**Status:** ready-for-agent

- [ ] (Maintainer) Hosted Postgres exists and an empty-database migration run against it is recorded (applied version observed), before the API first boots against it.
- [ ] (Maintainer) Render service runs the ticket-03 image with production env only: database URL, `APP_ENV=production`, HTTPS `WEB_ORIGIN` placeholder for the future web domain (or the Vercel domain once known), session secret (≥32 chars), Turnstile secret key, football-data token — each secret entered only in the Render env, nowhere in the repo.
- [ ] `GET /healthz` on the public API URL returns ok with database up, cold start on first request after idle is observed and noted (spin-down accepted per spec).
- [ ] Worker logs show both jobs running: RSS ingestion cycle completes and match sync completes against the hosted database (row counts or log lines as evidence).
- [ ] Booting the deployed config locally reproduces the same fail-fast behavior for missing production vars (ticket 01) — deployment config and code agree.
- [ ] The public API URL, chosen tiers, and monthly cost ($0 expected; flag immediately if any step demands payment) are recorded in the ticket comments.
- [ ] Go tests, `go vet`, `gofmt`, and the build pass.

## Comments
