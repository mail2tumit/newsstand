# Slice 4 — Public Deploy, Cloudflare & Portfolio Polish

Status: ready-for-agent
Created: 2026-12-12
Roadmap: `docs/learning-plan.md` → Slice 4

## Problem Statement

Newsstand runs only on the maintainer's machine: the web app, the API, the
worker, and Postgres all assume `localhost`, sign-in cannot be configured for
a real domain, Turnstile verification is skipped when its secret is absent,
and bot defense posture that was acceptable locally would be turned off in
production. There is no public URL to share, infrastructure knowledge
(DNS, TLS, cache headers, deployable artifacts) is unexercised, and the repo
has no README to present the system to an interviewer or a new contributor.

## Solution

Ship Newsstand to the public internet on managed free-tier-friendly
platforms: the web app on Vercel, the API and worker as one container on
Render's free web service tier, Postgres on a hosted free tier, and Cloudflare
providing DNS and real Turnstile keys. Production configuration fails fast
instead of silently degrading security controls, public reads carry correct
cache headers, images/avatars stay external (no uploads exist), and a root
README with an architecture diagram presents the system and its trade-offs.

## User Stories

1. As a reader, I want to open Newsstand at a public URL, so that I can read it without running anything locally.
2. As a reader, I want the site served over HTTPS everywhere, so that my connection and session cookie are protected.
3. As a signed-in reader, I want Google sign-in to work on the deployed domain and return me to the page I came from, so that the deployed experience matches local.
4. As a signed-in reader, I want posting and upvoting to require real Turnstile verification in production, so that bots cannot spam threads.
5. As a signed-in reader, I want my session cookie marked Secure in production, so that it never travels over plain HTTP.
6. As a reader, I want feed and Match Center pages to load fast from cache, so that the public site feels responsive.
7. As a reader, I want my personalized thread state (mine, upvoted, badges) to never be served from a shared cache, so that I never see someone else's viewer state.
8. As the maintainer, I want the API and worker deployed as reproducible containers from the repo, so that deploys are repeatable and reviewable.
9. As the maintainer, I want the database hosted separately from the app containers, so that data survives container redeploys.
10. As the maintainer, I want migrations applied to production explicitly and reproducibly, so schema changes are deliberate, not boot-time surprises.
11. As the maintainer, I want production startup to refuse to run when required security configuration is missing or points at localhost, so misconfiguration fails loudly at deploy time instead of silently disabling bot defense or breaking sign-in.
12. As the maintainer, I want to know running cost per month for every service, so that the deployment stays within a hobby budget and surprises are avoided before they happen.
13. As the maintainer, I want a rollback path (redeploy previous artifact / revert), so that a bad deploy is recoverable in minutes.
14. As the maintainer, I want health visibility after deploy, so that I can confirm API, database, worker jobs, and web are alive from the outside.
15. As an interviewer or contributor, I want a README with architecture diagram and local setup, so that I can understand and run the system without asking the author.
16. As a future maintainer, I want every secret's home documented (which platform env var, never in the repo), so that no credential leaks into client-visible config beyond the public Turnstile site key.
17. As a bot, I want community writes rejected in production when Turnstile is missing or the rate limit is exceeded, so that — as before — rejected writes store nothing.

## Implementation Decisions

### Platform shape

- Web app deploys to Vercel; its existing server-side `/api` rewrite points
  at the public API URL from environment, keeping the single-origin browser
  model from Slice 3 (cookies, OAuth callback, and post-login redirect all
  stay on the web origin).
- API server and worker deploy as one container image built from the repo
  on Render's free web service tier, with the container entrypoint running
  both processes under supervision: either process exiting terminates the
  container so the platform restarts it visibly, rather than leaving a
  silently stale worker.
- Accepted trade-off: free-tier services spin down after ~15 minutes idle
  and take ~a minute to wake. While asleep, RSS and match sync pause, and
  the first request (including an OAuth callback) waits for the wake;
  data catches up on the next run after waking. Paid always-on tiers
  (Render starter, Fly.io, a small VPS) remain the documented upgrade
  path and need no code change — only platform/config movement.
- Postgres is hosted separately on a free tier with no near-term expiry
  (Neon is the default choice); app containers never own the database.
- Cloudflare provides DNS (and registrar if a custom domain is bought) and
  Turnstile. A custom domain is optional for v1: platform subdomains are
  acceptable launch URLs; buying a domain must not block the deploy.
- Object storage (R2) is deferred: the app has no uploads; avatars and
  crests are external URLs. Revisit only if media uploads are ever built.

### Production configuration posture

- `APP_ENV=production` is set on the API. Production startup fails fast
  with a clear log line when `WEB_ORIGIN` is unset or not an HTTPS origin,
  and when `TURNSTILE_SECRET_KEY` is unset — the local-development skip
  postures from Slices 2–3 must never silently become the production default.
- Environment inventory is explicit per process: API-only secrets (Google
  client secret, session secret, Turnstile secret, database URL) live only
  in the API/worker platform env; the football-data token lives only in the
  worker; the web app receives only the public Turnstile site key and the
  API base URL for its server-side rewrite. Google credentials absent still
  degrade sign-in to a loud 503 rather than crashing reads, consistent with
  prior slices — but the deploy checklist treats that state as broken, not
  acceptable.
- Session cookies are Secure in production (existing `APP_ENV` behavior);
  the deployed `WEB_ORIGIN` must be the exact public origin registered as
  the Google OAuth redirect URI's host.

### Caching

- Public, viewer-independent GET responses (articles, competitions, teams,
  matches) carry `Cache-Control: public, max-age=60` with
  stale-while-revalidate, matching the web app's existing 60-second
  revalidation rhythm instead of inventing a second one. Exact header values
  are pinned by tests at the HTTP seam.
- Responses that are viewer-aware are never publicly cached: comment thread
  and reaction reads resolve `mine`/upvoted/badge state from the session and
  must be `private, no-store` (or equivalent never-shared-cache posture).
  Auth endpoints, all writes, and error responses are likewise never
  publicly cached; any response carrying `Set-Cookie` must not be cached by
  shared caches either.
- Health checks are uncached by construction (dynamic status), and no
  authenticated response may be served from the web app's ISR cache —
  community islands already bypass it and stay that way.

### Artifacts and operations

- One multi-stage container build produces the Go binaries (server and
  worker entry points from the same module); the web production build is
  the platform artifact. Local Docker Compose remains the dev database
  only; no new compose services are added for production parity beyond what
  the build needs.
- Migrations run as an explicit deploy step against the hosted database
  (one-off command during deploy), never automatically at API boot;
  the deploy runbook states the order: migrate, then roll API/worker, then
  web.
- Rollback is redeploying the previous image/artifact (platform history);
  no data rollback is attempted for additive migrations.
- Post-deploy verification is a checklist exercised through public URLs:
  health endpoints, sign-in round trip on the deployed origin, one
  Turnstile-gated comment, worker logs showing both jobs running.

### Documentation

- A root README is added: what Newsstand is, architecture diagram (the
  Slice 3 single-origin shape), per-process responsibilities, local setup
  (the existing mise tasks), production environment inventory, and the
  trade-offs an interviewer would ask about (HttpOnly JWT vs server
  sessions, rewrites vs CORS, derived counters, in-process rate limiting).

## Testing Decisions

One primary seam (existing), one supporting seam (existing), plus a smoke
checklist — no new test frameworks, no UI test framework.

- **HTTP seam (primary):** handler tests driving the router with the fake
  store, extended to assert cache headers per route class: public cacheable
  on viewer-independent reads; never-shared-cache on thread/reaction reads,
  auth endpoints, writes, errors, and `Set-Cookie` responses. Asserting
  header presence/absence at this seam is external behavior, consistent with
  prior slices' cookie-attribute assertions.
- **Config seam (supporting):** table tests over production env parsing in
  the style of the existing web-origin tests: production + missing/invalid
  `WEB_ORIGIN` fails fast; production + missing Turnstile secret fails fast;
  local development keeps today's defaults and warnings.
- **Artifact smoke (manual, checklist):** build the container image and
  production web build locally; run migrations against an empty database;
  boot server+worker against it; verify health endpoints and one full
  sign-in/comment round trip. The same checklist is re-run against the real
  deployment by the maintainer (registrations and secrets are human-owned
  steps, enumerated in Further Notes).

## Out of Scope

- Media uploads and object storage (R2/S3): no upload feature exists.
- Custom domain purchase: launch on platform subdomains is acceptable;
  wiring a bought domain is a follow-up configuration step, not a blocker.
- Autoscaling, multi-instance deployment, shared rate-limit store, and
  server-side session revocation (accepted trade-offs from Slice 3 stand).
- CDN configuration beyond response cache headers (no cache-rule tuning,
  no WAF rules) and analytics/monitoring SaaS integration.
- Google OAuth app verification: basic `openid/email/profile` scopes only;
  a verification submission is unnecessary and out of scope.
- Multi-environment parity (staging) and CI deploy pipelines beyond what
  the platforms provide natively by connecting the repo.

## Further Notes

- **Human-owned registrations (step-by-step at implementation time):**
  hosted Postgres account/project and connection string; Render account
  (free tier; no payment method needed); Vercel account
  and project import; Cloudflare account, Turnstile site keys (site key is
  public env for web, secret key is API-only env); Google OAuth client
  gains the production redirect URI on the existing client; optional custom
  domain purchase. The implementer prepares code/config/docs; the
  maintainer performs account creation and secret entry.
- **Cost posture:** the design targets $0/month end to end: Vercel Hobby,
  Render free web service (spin-down and cold starts accepted above),
  hosted Postgres free tier with no near-term expiry (Neon), Cloudflare
  DNS and Turnstile free. A custom domain, if bought, is roughly
  registrar cost per year. No payment method should be required to create
  any of these accounts at the chosen tiers; if a platform demands one,
  that is a signal to re-evaluate the choice in the ticket, not to pay
  silently.
- **Sequencing:** nothing here depends on new product features; Slice 4 can
  start immediately after Slice 3 lands. Cache headers and production
  fail-fast config are code changes in this repo; platform account setup is
  the maintainer's checklist tracked in the tickets, not hidden in prose.
- **Glossary:** no new domain terms; deploy vocabulary follows the roadmap
  (public deploy, cache headers) without entering `CONTEXT.md`, which
  remains product glossary only.
