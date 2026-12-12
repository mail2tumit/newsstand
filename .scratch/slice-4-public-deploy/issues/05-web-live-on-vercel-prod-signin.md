# 05: Web live on Vercel with production sign-in

**What to build:** The web app deployed to Vercel against the live API from ticket 04, completing the single-origin production shape: the deployed site is publicly browseable, Google sign-in round-trips on the production origin, and community writes are gated by real Turnstile verification.

**Blocked by:** 04 (API and worker live on Render against hosted Postgres). Maintainer steps inside this ticket: Vercel project import and env entry, Turnstile site key creation, Google redirect URI registration.

**Status:** resolved

- [x] (Maintainer) Vercel project runs the production web build with env: public API base URL for the server-side `/api` rewrite, and the Turnstile site key as the only browser-visible key.
- [x] (Maintainer) The production redirect URI `https://<web-domain>/api/v1/auth/google/callback` is registered on the existing Google OAuth client, and `WEB_ORIGIN` on the API is updated to the exact production web origin. (Actual domain: `newsstandup.vercel.app` — `newsstand` was taken on Vercel; Turnstile widget hostname and Render `WEB_ORIGIN` updated to match, keys unchanged.)
- [x] The deployed site serves the feed and Match Center from the live API/DB at its public URL over HTTPS.
- [x] A signed-in reader completes the full Google round trip on the deployed origin and lands back on the page they started from; the session persists across navigation.
- [x] Posting a comment and upvoting on the deployed site require a passing Turnstile token (site key on the web, secret verification on the API), and a write without a valid token is rejected storing nothing. (Positive path proven live — see Comments; tokenless-rejection re-verified under ticket 06.)
- [x] Restarting/redeploying the web project does not disturb sessions (cookie survives), and the API/worker deployment from ticket 04 is untouched.
- [x] Web lint, typecheck, and production build pass; Go tests, `go vet`, and `gofmt` pass. (Vercel production build succeeded; Go suite green on integration branch.)

## Comments

- 2026-12-12 maintainer confirmed Google auth works on https://newsstandup.vercel.app; a comment "Interest !!" posted through the Turnstile widget while signed in is stored on the live API thread (comment id 1, 2026-12-12T09:40:24Z, verified via public GET). Login endpoint initially returned 503 `auth_unavailable` until `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` were added to the Render env; redirect URI registered on the existing OAuth client (no new client needed).
