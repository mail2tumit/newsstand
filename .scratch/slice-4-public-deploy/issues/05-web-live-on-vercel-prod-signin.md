# 05: Web live on Vercel with production sign-in

**What to build:** The web app deployed to Vercel against the live API from ticket 04, completing the single-origin production shape: the deployed site is publicly browseable, Google sign-in round-trips on the production origin, and community writes are gated by real Turnstile verification.

**Blocked by:** 04 (API and worker live on Render against hosted Postgres). Maintainer steps inside this ticket: Vercel project import and env entry, Turnstile site key creation, Google redirect URI registration.

**Status:** ready-for-agent

- [ ] (Maintainer) Vercel project runs the production web build with env: public API base URL for the server-side `/api` rewrite, and the Turnstile site key as the only browser-visible key.
- [ ] (Maintainer) The production redirect URI `https://<web-domain>/api/v1/auth/google/callback` is registered on the existing Google OAuth client, and `WEB_ORIGIN` on the API is updated to the exact production web origin.
- [ ] The deployed site serves the feed and Match Center from the live API/DB at its public URL over HTTPS.
- [ ] A signed-in reader completes the full Google round trip on the deployed origin and lands back on the page they started from; the session persists across navigation.
- [ ] Posting a comment and upvoting on the deployed site require a passing Turnstile token (site key on the web, secret verification on the API), and a write without a valid token is rejected storing nothing.
- [ ] Restarting/redeploying the web project does not disturb sessions (cookie survives), and the API/worker deployment from ticket 04 is untouched.
- [ ] Web lint, typecheck, and production build pass; Go tests, `go vet`, and `gofmt` pass.

## Comments
