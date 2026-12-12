# 07: README and production runbook

**What to build:** An interviewer-ready root README and deploy runbook presenting the whole system — architecture, local setup, production env inventory, costs, and rollback — accurate against the live deployment from tickets 04–06.

**Blocked by:** 05 (web live on Vercel with production sign-in). The verification evidence from ticket 06 should be reflected where relevant.

**Status:** ready-for-agent

- [ ] Root README states what Newsstand is, lists the slices, and links the local spec/ticket tracker locations.
- [ ] README includes an architecture diagram of the deployed shape (browser → web origin → `/api` rewrite → API/worker → hosted Postgres → external providers) using the domain glossary terms.
- [ ] Local setup section reproduces a working dev boot using only the documented commands (mise tasks, env file), verified by following it literally.
- [ ] Production runbook section lists, per process, every environment variable and where it lives (platform env only), plus the deploy order (migrate → API/worker → web) and rollback steps rehearsed in ticket 06.
- [ ] Cost table states each service, tier, and monthly cost actually incurred (expected $0 end to end at chosen tiers), and the accepted cold-start trade-off in one honest paragraph.
- [ ] Trade-offs section covers: HttpOnly JWT vs server sessions, same-origin rewrite vs CORS, derived counters, in-process rate limiting, and the deferred JWT library — matching the spec decisions, no aspirational claims.
- [ ] No secret value, account email, or client secret appears anywhere in the README; only variable names and public URLs.

## Comments
