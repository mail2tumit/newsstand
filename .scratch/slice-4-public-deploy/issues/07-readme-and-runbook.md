# 07: README and production runbook

**What to build:** An interviewer-ready root README and deploy runbook presenting the whole system — architecture, local setup, production env inventory, costs, and rollback — accurate against the live deployment from tickets 04–06.

**Blocked by:** 05 (web live on Vercel with production sign-in). The verification evidence from ticket 06 should be reflected where relevant.

**Status:** ready-for-agent

- [x] Root README states what Newsstand is, lists the slices, and links the local spec/ticket tracker locations.
- [x] README includes an architecture diagram of the deployed shape (browser → web origin → `/api` rewrite → API/worker → hosted Postgres → external providers) using the domain glossary terms.
- [x] Local setup section reproduces a working dev boot using only the documented commands (mise tasks, env file), verified by following it literally. (Verified 2026-12-12 in env-var-less shell: db:up healthy, db:migrate 00001–00006, api healthz ok + articles, worker RSS+match cycles complete, web 307→/articles 200 with /api rewrite OK. Task name is `web`, not `web:dev`; a stale foreign `newsstand-postgres` container had to be removed first — noted in README.)
- [ ] Production runbook section lists, per process, every environment variable and where it lives (platform env only), plus the deploy order (migrate → API/worker → web) and rollback steps rehearsed in ticket 06. (Env inventory, deploy order, and rollback steps documented in README; rollback *rehearsal* is ticket 06's still-open checklist, so this box stays unticked until then.)
- [x] Cost table states each service, tier, and monthly cost actually incurred (expected $0 end to end at chosen tiers), and the accepted cold-start trade-off in one honest paragraph.
- [x] Trade-offs section covers: HttpOnly JWT vs server sessions, same-origin rewrite vs CORS, derived counters, in-process rate limiting, and the deferred JWT library — matching the spec decisions, no aspirational claims.
- [x] No secret value, account email, or client secret appears anywhere in the README; only variable names and public URLs. (Grepped README for connection strings, tokens, JWT-shaped and email patterns before commit: clean. Public URLs only.)

## Comments
- 2026-12-12: Root README.md created with architecture diagram, literally verified local setup (db:up → db:migrate → api/worker/web boot in env-var-less shell), production runbook (per-process env inventory with no values, migrate → API/worker → web order, goose-direct migration gotcha, bare-value secret entry, rollback via platform redeploy-previous, $0 cost table, cold-start trade-off), and trade-offs section matching spec decisions. Grepped README for secret-shaped strings before commit: clean. Runbook box left unticked only for the ticket-06 rollback rehearsal, which remains ticket 06's open checklist.
