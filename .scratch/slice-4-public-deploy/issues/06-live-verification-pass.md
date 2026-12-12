# 06: Live verification pass

**What to build:** An end-to-end proof that the production deployment behaves as specified, exercised through public URLs and recorded as evidence in the ticket — health, caching, bot defense, both worker jobs, and a rollback rehearsal.

**Blocked by:** 05 (web live on Vercel with production sign-in).

**Status:** ready-for-agent

- [ ] `GET /healthz` on the public API URL returns ok/database-up, and the web app's pages load from the live API.
- [ ] Public GET responses (articles, matches, competitions, teams) show the ticket-02 cache headers via the public URLs; thread/auth/write responses show no public caching, and no authenticated response is served to a second, signed-out request from cache.
- [ ] A community write without a valid Turnstile token is rejected in production and stores nothing; the same write with the widget token succeeds and appears in the thread.
- [ ] Worker logs/DB show RSS ingestion and match sync both completing on their intervals in production.
- [ ] Rollback is rehearsed: redeploying the previous API artifact (and web deployment if applicable) restores the prior version, with the exact platform steps recorded.
- [ ] Cold-start behavior is observed and recorded (first request after idle on the free tier) so the accepted trade-off is evidenced, not assumed.
- [ ] All evidence (commands, key outputs, timestamps) is pasted into the ticket comments; any failure found is fixed or split into a follow-up ticket blocked by this one.

## Comments
