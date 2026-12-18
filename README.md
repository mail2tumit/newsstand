# Newsstand

Newsstand is a football news reader and discussion site. A Feed of Articles
(newest first, filterable by League and Source) comes from public RSS feeds;
the Match Center shows competitions, teams, and matches synced from
football-data.org; signed-in Users (Google sign-in) can post Comments and
upvote with Reactions, optionally choosing a Favourite Team shown as a badge
beside their name. Domain terms (Article, Source, League, Feed, Outlet, User,
Comment, Reaction, Favourite Team) are defined in
[`CONTEXT.md`](CONTEXT.md).

The system is built in learning-focused slices; each slice has a spec and
numbered tickets under `.scratch/` (conventions in
`docs/agents/issue-tracker.md`):

- **Slice 1 — News Feed** (`.scratch/slice-1-news-feed/`): Feed and Article
  pages served from Postgres, RSS ingestion in a background worker.
- **Slice 2 — Match Center** (`.scratch/slice-2-match-center/`): competitions,
  teams, and matches synced from football-data.org into Postgres.
- **Slice 3 — Community Threads** (`.scratch/slice-3-community-threads/`):
  Google OAuth sign-in, Comments, Reactions, Favourite Team, and per-IP
  rate limiting.
- **Slice 4 — Public Deploy** (`.scratch/slice-4-public-deploy/`): production
  config fail-fast, `Cache-Control` headers, container image, and the live
  deployment described in the runbook below.

Live site: **https://newsstandup.vercel.app** · API:
**https://newsstand-api.onrender.com** (`GET /api/v1/healthz` should return
`status: ok`, `database: up`).

## Architecture

The browser only ever talks to one origin — the web app. Next.js rewrites
`/api/*` server-side to the API, so cookies, the OAuth callback, and the
post-login redirect all stay on the web origin and there is no CORS to
configure. The API server and the worker run as separate processes in one
Render container under a supervisor: either process exiting takes the
container down so the platform restarts it visibly, instead of leaving a
silently stale worker.

```mermaid
flowchart LR
    B["Browser"] -->|single origin| W["Web origin (Next.js, Vercel)<br/>https://newsstandup.vercel.app"]
    W -->|Next.js /api rewrite<br/>API_INTERNAL_URL| API["API + worker container (Render)<br/>server + worker, supervised<br/>https://newsstand-api.onrender.com"]
    API -->|"DATABASE_URL"| DB[("Neon Postgres (free tier)")]
    WKR["Worker jobs (same Render container): RSS<br/>ingestion + football-data match sync"] --> DB
    API -->|"Google token exchange"| G["Google OAuth"]
    WKR2["Public feeds / football-data.org"] --> WKR
```

Per-process responsibilities:

- **Web (`apps/web`, Next.js on Vercel):** renders the Feed, Article, and
  Match Center pages; its `/api` rewrite proxies browser API calls to the
  API. It holds no secrets.
- **API server (`apps/api/cmd/server`):** serves every `/api/v1` endpoint —
  Articles, competitions/teams/matches, Google sign-in and session cookie,
  Comments, Reactions, Favourite Team. Production startup fails fast when
  `WEB_ORIGIN` is not an HTTPS origin.
- **Worker (`apps/api/cmd/worker`):** polls Source RSS feeds into Articles
  (default every 10m) and syncs matches from football-data.org (default
  every 15m). It deliberately never loads auth secrets.
- **Postgres (Neon in production, Docker locally):** the single store for
  Articles, matches, Users, Comments, and Reactions. App containers never
  own the database, so data survives container redeploys.
- **External providers:** outlet RSS feeds and football-data.org (worker
  ingestion), Google OAuth (sign-in). Avatars and crests are external URLs;
  the app has no uploads and no object storage.

Public, viewer-independent GETs (articles, competitions, teams, matches)
carry `Cache-Control: public, max-age=60, stale-while-revalidate=60`.
Viewer-aware reads (comment threads with mine/upvoted/badge state), auth
endpoints, writes, errors, and any `Set-Cookie` response are never publicly
cached.

## Local setup

Prerequisites: [mise](https://mise.jv.sh/) (pins Go, Node, pnpm, `goose`,
`sqlc`, `oapi-codegen` in `mise.toml`) and Docker (for local Postgres).
No `.env` file is needed: every variable has the same default in code
(see `.env.example`, which is a reference checklist, not a file to create).
Optional local secrets (Google, football-data token) go in a gitignored
`mise.local.toml` under `[env]` — see `.env.example`. Without them, sign-in
reports unavailable and match sync logs as disabled, while reads work
normally.

From the repo root, run everything with one command (after `pnpm install` once):

```sh
pnpm install            # once, installs web workspace deps
mise run dev            # DB up + migrate, then API, worker and web together
```

Or run each piece in its own terminal (plus one-off setup commands):

```sh
pnpm install            # once, installs web workspace deps
mise run db:up          # start local PostgreSQL (docker compose)
mise run db:migrate     # apply goose migrations (00001–00006)
mise run api            # terminal 1: Go API on :8080
mise run worker         # terminal 2: RSS + match-sync worker
mise run web            # terminal 3: Next.js dev server on :3000
```

Then open http://localhost:3000 (redirects to `/articles`) and check
`curl http://localhost:8080/api/v1/healthz` returns
`{"database":"up","service":"newsstand-api","status":"ok",...}`.

Verified literally on a clean checkout shell with no env vars set
(2026-12-12): `mise run db:up` brought Postgres healthy, `db:migrate`
applied 00001–00006, `api` served `/api/v1/healthz` and `/articles`,
`worker` completed an RSS cycle (3 Sources, 153 Articles stored/updated)
and a match-sync cycle (2 competitions, 36 matches), and `web` served `/`
(307 → `/articles`, HTTP 200) with the `/api` rewrite through the web
origin returning the healthz payload. Notes from that run:

- The mise task is `web` (there is no `web:dev` task); the root script
  `pnpm dev:web` is an equivalent alias.
- If `db:up` fails with a container-name conflict, an old
  `newsstand-postgres` container from another checkout is squatting on the
  hardcoded name — remove it (`docker rm -f newsstand-postgres`) or
  `mise run db:down` in the other checkout, then retry.
- Tests: `mise run test` (`test:api` = `go test ./...` in `apps/api`,
  `test:web` = lint + typecheck). Codegen: `mise run gen`.

## Production runbook

Live shape: web on Vercel (root directory `apps/web`), API+worker as one
Docker image from the repo root on Render's free web service, Postgres on
Neon (free tier), one Google OAuth client with both the localhost and
production redirect URIs registered.

### Environment inventory (names and homes only — never values in the repo)

| Variable | Lives in | Notes |
| --- | --- | --- |
| `DATABASE_URL` | Render (API+worker) | Neon connection string |
| `APP_ENV` | Render | `production`: Secure cookies, fail-fast checks |
| `COOKIE_SECURE` | Render (optional) | **Must stay unset in production** — `false` forces Secure cookies OFF; the safe default is Secure via `APP_ENV=production` |
| `WEB_ORIGIN` | Render | Exact public web origin, e.g. `https://newsstandup.vercel.app` |
| `GOOGLE_CLIENT_ID` | Render | API server only |
| `GOOGLE_CLIENT_SECRET` | Render | API server only, secret |
| `SESSION_SECRET` | Render | API server only, secret, ≥ 32 chars |
| `FOOTBALL_DATA_API_TOKEN` | Render | Worker only, secret, 32 chars |
| `NEON_STORAGE_ENDPOINT` | Render | API server only; Neon Object Storage S3 endpoint |
| `NEON_STORAGE_REGION` | Render | API server only; branch region |
| `NEON_STORAGE_BUCKET` | Render | API server only; public-read bucket name |
| `NEON_STORAGE_ACCESS_KEY_ID` | Render | API server only, secret |
| `NEON_STORAGE_SECRET_ACCESS_KEY` | Render | API server only, secret |
| `IMAGEKIT_URL_ENDPOINT` | Render (optional) | API server only; unset returns the Neon public URL |
| `API_INTERNAL_URL` | Vercel | Public API base URL for the server-side `/api` rewrite |
| `NEXT_PUBLIC_SITE_URL` | Vercel | `https://newsstandup.vercel.app`; **should be set in production** — unset defaults the metadata base to `http://localhost:3000` |
| `SERVER_BIN` / `WORKER_BIN` / `SUPERVISOR_GRACE` | Container-internal | Supervisor test seams only; unset in production (image defaults apply) |

The worker loads no auth secrets; the web app holds no secrets beyond the
public site key. Without the `NEON_STORAGE_*` values, image uploads return
503 and the rest of the site still works. `PORT` is injected by Render (the
server also honors `API_PORT` locally). Optional worker tuning vars (`WORKER_POLL_INTERVAL`,
`WORKER_MATCH_SYNC_INTERVAL`, `COMPETITION_CODES`, `MATCH_SYNC_FROM_DAYS`,
`MATCH_SYNC_TO_DAYS`) have code defaults and are unset in production.

### Deploy order: migrate → API/worker → web

1. **Migrate the hosted database explicitly, never at API boot.** Use the
   direct form against the target URL:
   `goose postgres '<neon-url>' up`. Do **not** use `mise run db:migrate`
   for a remote database: `mise.local.toml` `[env]` values override shell
   env, so that command silently migrates your *local* database instead
   (this bit us on the first deploy — see ticket 04 comments).
2. **Roll the API/worker container** (Render deploys on push/merge; or
   Manual Deploy → Deploy latest commit). Enter env values bare — no
   surrounding quotes — and check secret lengths in the platform UI
   (`SESSION_SECRET` ≥ 32 chars, `FOOTBALL_DATA_API_TOKEN` exactly 32
   chars; a quoted paste once invalidated a token).
3. **Roll the web app** (Vercel deploys from `apps/web`).
4. **Verify through public URLs:** `GET /api/v1/healthz` on the Render URL
   returns ok/database-up; the site loads the Feed and Match Center over
   HTTPS; a Google sign-in round trip lands back on the originating page;
   one comment posts; Render logs show the RSS cycle and match sync
   completing.

### Rollback

- **API/worker:** Render → service → Deploys → redeploy the previous
  deploy. No data rollback: migrations in this project are additive, and a
  previous image tolerates newer additive schema.
- **Web:** Vercel → deployments → promote/redeploy the previous
  production deployment. Sessions are cookies signed by the API, so
  rolling the web tier does not disturb sign-ins. (Documented but not
  rehearsed — only the Render/API rollback was rehearsed; see ticket 06.)

### Cost

| Service | Tier | Monthly cost |
| --- | --- | --- |
| Vercel (web) | Hobby | $0 |
| Render (API+worker container) | Free web service | $0 |
| Neon (Postgres) | Free | $0 |
| Cloudflare (DNS) | Free | $0 |
| Google OAuth | — | $0 |
| **Total** | | **$0/month** |

No payment method was required at any step. If a platform starts demanding
one, treat that as a signal to re-evaluate the tier choice, not to pay
silently. Paid always-on tiers (Render starter, Fly.io, a small VPS) are
the upgrade path and need no code change — only platform/config movement.

### Cold starts (accepted trade-off)

Render's free web service spins down after ~15 minutes idle and takes
~a minute to wake (figures from Render's docs; measured 2026-12-12:
first request after 15 min idle 0.88s vs 0.07s warm — deep spin-down
was not observed in that window, likely kept awake by live web traffic).
While asleep, RSS ingestion and match sync pause, and
the first request — including an OAuth callback — waits for the wake;
ingestion catches up on the next poll after waking. This is accepted at
$0/month: correctness is unaffected (a community write simply waits for
the container, then succeeds or is rejected as usual), only latency and
data freshness suffer. If it ever matters, move the service to a paid
always-on tier; nothing else changes.

## Trade-offs

Decisions recorded in the slice specs (`.scratch/*/spec.md`), stated
plainly rather than aspirationally:

- **HttpOnly hand-rolled JWT vs server sessions.** The session is an HS256
  JWT signed with the standard library only (`apps/api/internal/auth`) —
  one signing format did not justify a JWT dependency. It lives in an
  HttpOnly cookie (Secure in production), so scripts cannot read it. The
  cost: no server-side revocation — sign-out clears the cookie, but a
  copied token stays valid until its 7-day expiry. Server-side sessions
  would add revocation at the price of a session store lookup per request.
- **Same-origin rewrite vs CORS.** The browser calls only the web origin;
  Next.js rewrites `/api/*` to the API server-side. Cookies, OAuth
  callbacks, and post-login redirects therefore stay on one origin with
  zero CORS configuration. The cost: the web tier is on the path for every
  API call, and the API's public URL is a deployment detail, not something
  browsers ever see.
- **Derived counters.** Upvote counts are derived at read time
  (`COUNT(*)` over Reactions), not stored as denormalized counters that
  must be kept in sync. Drift is impossible and the schema stays simple;
  the cost is an aggregation per read, fine at this scale, and the first
  thing to revisit only if thread reads ever get hot.
- **In-process rate limiting.** Comment and Reaction writes are limited
  per IP by in-memory limiters (10/min and 60/min) inside the API process.
  No shared store is needed while a single container instance serves
  traffic; the cost is that limits are per-instance and reset on restart,
  so multi-instance deployment would need a shared limiter.
- **Deferred JWT library.** Hand-rolled HS256 now; a library would be
  justified by key rotation, asymmetric keys, or a second token format —
  none of which exist here. The minimum-secret-length refusal (≥ 32
  bytes) is the guardrail that keeps a short placeholder secret from
  silently signing forgeable sessions.

## Repo layout

- `apps/web` — Next.js app (Vercel; root directory for the project).
- `apps/api` — Go module: `cmd/server`, `cmd/worker`, `cmd/supervisor`
  (the container entrypoint), `internal/` packages, `db/migrations`
  (goose), `db/queries` (sqlc inputs).
- `contracts/openapi.yaml` — the shared API contract both sides generate
  from (`mise run gen`).
- `Dockerfile` — multi-stage build from the repo root (Render build
  context); `docker-compose.yml` is local Postgres only.
- `.scratch/` — slice specs/tickets (local tracker, see
  `docs/agents/issue-tracker.md`); `docs/learning-plan.md` — the slice
  roadmap; `CONTEXT.md` — domain glossary.
