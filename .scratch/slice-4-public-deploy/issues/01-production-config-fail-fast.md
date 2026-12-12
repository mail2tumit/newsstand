# 01: Production config fail-fast

**What to build:** Starting the API with `APP_ENV=production` refuses to run when required production configuration is missing or unsafe, so a bad deploy fails loudly at boot instead of silently disabling bot defense or stranding sign-in on a localhost redirect. Local development keeps exactly today's defaults and warnings.

**Blocked by:** none.

**Status:** ready-for-agent

- [x] With `APP_ENV=production` and `WEB_ORIGIN` unset, empty, non-HTTPS, or not a bare origin, the API exits at startup with a clear log line naming the problem; the localhost default is never used in production.
- [x] With `APP_ENV=production` and `TURNSTILE_SECRET_KEY` unset or empty, the API exits at startup with a clear log line; the local "skip verification with warning" posture is unreachable in production.
- [x] With a valid HTTPS `WEB_ORIGIN` and a Turnstile secret present, production boot succeeds and sign-in configuration behaves as before (including the existing loud 503 when Google credentials are absent).
- [x] Non-production behavior is unchanged: unset `WEB_ORIGIN` defaults as today, Turnstile skip still warns and proceeds, and no other env handling changes.
- [x] Config-seam table tests cover: production missing/invalid each required value, production valid, and the non-production defaults — following the existing web-origin test patterns.
- [x] Go tests, `go vet`, `gofmt`, and the build pass.

## Comments
