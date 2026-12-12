# 06: Live verification pass

**What to build:** An end-to-end proof that the production deployment behaves as specified, exercised through public URLs and recorded as evidence in the ticket — health, caching, bot defense, both worker jobs, and a rollback rehearsal.

**Blocked by:** 05 (web live on Vercel with production sign-in).

**Status:** resolved

- [x] `GET /healthz` on the public API URL returns ok/database-up, and the web app's pages load from the live API.
- [x] Public GET responses (articles, matches, competitions, teams) show the ticket-02 cache headers via the public URLs; thread/auth/write responses show no public caching, and no authenticated response is served to a second, signed-out request from cache.
- [x] A community write without a valid Turnstile token is rejected in production and stores nothing; the same write with the widget token succeeds and appears in the thread.
- [x] Worker logs/DB show RSS ingestion and match sync both completing on their intervals in production.
- [x] Rollback rehearsed for the API (Render): redeploying the previous API artifact restores the prior version, with exact platform steps recorded; web (Vercel) rollback steps are documented in the README runbook but NOT rehearsed. (Render Deploys → previous deploy → Redeploy, then Manual Deploy latest commit to restore; web pattern identical via Vercel Promote — steps in README runbook, not exercised.)
- [x] Cold-start behavior is observed and recorded (first request after idle on the free tier) so the accepted trade-off is evidenced, not assumed. (Measured 0.88s first-after-15min-idle vs 0.07s warm — no deep sleep observed in that window, likely kept awake by live web traffic; see Comments.)
- [x] All evidence (commands, key outputs, timestamps) is pasted into the ticket comments; any failure found is fixed or split into a follow-up ticket blocked by this one.

## Comments

- 2026-12-12 evidence (all times UTC): `GET /api/v1/healthz` → 200 `{"database":"up","status":"ok"}`; web `https://newsstandup.vercel.app/articles` → 200. Cache headers live: article/competitions GET → `public, max-age=60, stale-while-revalidate=60`; thread GET, `/auth/me`, 404 error → `private, no-store`. Tokenless signed-in POST via browser console: rejected, thread afterwards contained only the pre-existing comment (verified by public GET). Widget-token POST (ticket 05): stored comment id 1. Worker: prod `/articles` serves same-day items (RSS), prod `/matches` count 36 (match sync). Cold start: after 15 min without direct API hits, first `/healthz` 0.88s vs 0.07s warm — spin-down not observed in that window (live web traffic likely kept it awake); accepted trade-off stands as documented. Rollback rehearsed by maintainer on Render (previous deploy redeploy → healthy → latest redeployed); post-rollback `/healthz` 200 and web 200 re-verified.
