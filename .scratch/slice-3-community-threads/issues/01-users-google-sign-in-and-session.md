# 01: Users, Google sign-in, and session

**What to build:** The identity foundation the rest of Slice 3 stands on, and its first ticket (implementation starts after Slice 2 issue 04 lands, per the spec's sequencing note). A reader can sign in with Google, stay signed in across the article feed and Match Center, and sign out again — with no password anywhere and no credential ever reaching the browser.

A `users` table keyed by Google's stable subject claim (unique) stores email, display name, avatar URL, and a nullable favourite-team reference to the existing teams table. Login is a full authorization-code flow handled by the API: a login endpoint redirects to Google carrying a CSRF `state` bound to a short-lived cookie; the callback validates state, exchanges the code and fetches the Google profile server-side, upserts the user by subject (refreshing profile fields on each sign-in), and redirects back to the web origin the reader came from — carried through the state cookie, never an unchecked query parameter. The session is a signed JWT in an HttpOnly cookie (`SameSite=Lax`, `Path=/`, `Secure` outside local development, seven-day expiry, no refresh token), set through the existing `/api/*` rewrite. A "who am I" read returns the signed-in user or 401; logout clears the cookie. Auth resolves per request: reads treat an absent, invalid, or expired cookie as anonymous, writes will require a valid session (enforced by later tickets).

Google client credentials, the signing secret, and later the Turnstile secret are API-server-only configuration, read only in the server process — never the shared or worker configuration, never the web bundle. When Google credentials are absent, login and callback report sign-in unavailable (503) with a clear log line while every existing read path keeps working, mirroring Slice 2's missing-token posture. The OpenAPI contract gains the auth endpoints and both sides' types regenerate. `CONTEXT.md` gains the new domain terms this slice introduces (User, and the terms later tickets add), so implementation language does not drift.

The Google exchange/profile calls sit behind a small injected interface over an HTTP client, tested against a local test server asserting request shape, decoding, and error mapping — no test contacts Google or needs real credentials.

**Blocked by:** none.

**Status:** resolved

- [x] A migration creates the `users` table with the Google subject unique, profile fields, a nullable favourite-team reference to teams, and timestamps; generated queries upsert a user by subject and read one by ID.
- [x] Login redirects to Google with a `state` value bound to a short-lived cookie; the callback rejects a mismatched or missing state, exchanges the code, and upserts the user by subject, refreshing email, name, and avatar on repeat sign-ins.
- [x] The callback redirects to the web origin recorded at login time; a tampered return path is not honored.
- [x] On success the response sets the session cookie with `HttpOnly`, `SameSite=Lax`, `Path=/`, seven-day expiry, and `Secure` outside local development; no token appears in any response body or redirect URL.
- [x] The "who am I" read returns the signed-in user (including favourite team) with a valid session and 401 without one; logout clears the cookie and succeeds even when already signed out.
- [x] An expired, malformed, or wrongly signed cookie reads as anonymous (401 on this endpoint) rather than an error, and existing anonymous reads are unaffected.
- [x] Google credentials and the signing secret load from API-server-only configuration and are documented as empty placeholders in `.env.example`; nothing secret is added to web-visible or shared configuration.
- [x] With Google credentials unset, login and callback return 503 with a clear log line, and the feed, Match Center, health check, and workers behave exactly as before.
- [x] Tests drive the router with a fake store, fake Google provider, and fixed clock: login redirect shape, state rejection, callback upsert and cookie attributes, who-am-I with/without/expired session, logout, and the credentials-absent path. Provider-client tests use a local test server; no network or real credentials anywhere.
- [x] `CONTEXT.md` defines User (and favourite Team usage) in the project's voice.
- [x] Go tests, `go vet`, `gofmt`, typecheck, and the build pass, with generated types regenerated on both sides and no hand-written duplicates.

## Comments

Resolved by f5c928f and eea4aff; callback-503, return-path, and secret-guard fixes in 3784c2f (see /tmp/newsstand-slice3/fixes-report.md).
