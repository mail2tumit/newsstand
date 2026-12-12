# 04: Bot defense — Turnstile verification and per-IP rate limiting

**What to build:** The spam gate in front of every community write, landed before any UI exposes posting. A write that arrives without a valid Turnstile token, or faster than the per-IP budget allows, is rejected before anything is stored — while a local clone without Cloudflare credentials still runs.

Turnstile verification sits behind a small injected verifier interface over an HTTP client, mirroring Slice 2's provider-client seam. Comment creation and reaction writes carry a client-obtained token; the API verifies it server-side with the secret before any row is written. A missing, invalid, or unverifiable token fails closed — including when the verifier itself is unreachable. When no Turnstile secret is configured, verification is skipped with a warning log line (documented local-development posture, mirroring Slice 2's missing-token policy; the spec requires the secret in any real deployment, which Slice 4 enforces). Only the public site key ever reaches the browser, documented alongside the server secret placeholder in `.env.example`.

Independently, a per-IP rate limiter in the API bounds write frequency: 10 comment creations and 60 reaction writes per minute per IP by default, exceeded requests rejected with 429 and a retry hint. The limiter is in-process for this slice's single API instance. Checks run before the write settles, so a rejected request creates no comment, reply, or reaction — and a rejected request with a valid session still leaves all state untouched.

**Blocked by:** 02 (comment threads API), 03 (upvote reactions and favourite team API).

**Status:** resolved

- [x] Comment creation and reaction writes require a Turnstile token that the API verifies server-side before writing; the token is accepted in the write payload and never echoed back.
- [x] Invalid tokens and an unreachable verifier fail closed: the write is rejected, an error is returned, and the fake store shows no new comment or reaction.
- [x] With no Turnstile secret configured, verification is skipped with a warning log line, writes proceed, and the posture is documented where the placeholder lives so it cannot be mistaken for production configuration.
- [x] The Turnstile secret is API-server-only configuration; only the public site key is documented for the web app, with empty placeholders in `.env.example` and no real keys anywhere in the repo.
- [x] Per-IP limiting bounds comment creations to 10/minute and reaction writes to 60/minute by default; exceeding either returns 429 with a retry hint and writes nothing, while other IPs and read traffic are unaffected.
- [x] Edit, delete, and favourite-team writes are not Turnstile-gated (ownership and session already gate them), but their rate behavior, if any, is whatever this ticket documents explicitly.
- [x] Tests use a fake verifier and a controllable clock at the HTTP seam — valid, invalid, missing, and verifier-down tokens; limit exceeded per bucket and per IP; rejected writes leave the store unchanged — plus `httptest` coverage of the verifier client's request shape, decoding, and error mapping. No network, no real keys.
- [x] Go tests, `go vet`, `gofmt`, and the build pass.

## Comments

Resolved by eea4aff; skip/limiter/withdraw tests and fixes in 3784c2f (see /tmp/newsstand-slice3/fixes-report.md).
