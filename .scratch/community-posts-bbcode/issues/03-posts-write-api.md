# 03: Create and delete post API

**What to build:** The write endpoints for Community posts, gated by the same defenses as Comments. A signed-in reader creates a post after Turnstile and the per-IP limiter pass, and deletes their own post later. Nothing is written when any check fails.

The OpenAPI contract gains:

- `POST /api/v1/posts` — create. Requires a valid session (401 otherwise), Turnstile verification through existing bot-defense plumbing, and the post rate limiter. Server-side validation uses `internal/posts`:
  - title 1–200 characters (`invalid_title`);
  - body non-empty, max 600 words (`post_too_long`), max 8000 characters (`invalid_body`);
  - reference URL and cover image URL optional, absolute http(s), max 2048 characters (`invalid_reference_url`, `invalid_image_url`);
  - body URLs pass the BBCode allowlist (`invalid_url`, `invalid_embed_url`, `invalid_body`).
  - On success generate a unique slug with `internal/posts` (random suffix, retry on unique conflict up to 3 times) and return 201 with the full post JSON, including `wordCount` and `readingMinutes`.
- `DELETE /api/v1/posts/{id}` — delete the signed-in user's own post. Requires a session and the post limiter; no Turnstile, matching comment deletion. 204 on success, 403 for another user's post, 404 when missing. Hard delete.

Add a third limiter to `WithRateLimiters(comments, reactions, posts)` and wire `ratelimit.New(5, nil)` in the server entrypoint. Post writes stay `private, no-store`.

The handler is an imperative shell: authenticate, rate-limit, verify Turnstile, call `internal/posts` for validation and slug, then write the row. Rules stay in the core.

**Blocked by:** 01 (post rules — functional core), 02 (posts table and read API).

**Status:** resolved

- [x] `POST /api/v1/posts` creates a post for a signed-in user with a valid Turnstile token and returns 201 with the created post, its generated slug, `wordCount`, and `readingMinutes`.
- [x] Unauthenticated create returns 401; a failed or unreachable Turnstile fails closed; an exceeded post limiter returns 429 with a retry hint — all change nothing in the store.
- [x] Validation rejects bad title, empty body, over 600 words including Thai text, over 8000 characters, non-http(s) reference or image URLs, and body URLs outside the allowlist or short links — each with its documented error code.
- [x] A Thai-only title produces a slug ending in the random suffix and never falls back to the Article helper; a duplicate slug retries and succeeds.
- [x] `DELETE /api/v1/posts/{id}` deletes only the author's post, returns 204, is rate-limited, and is not Turnstile-gated; another user's attempt returns 403 and a missing id returns 404.
- [x] The post limiter is independent of the comment and reaction limiters, wired as the third argument in server setup.
- [x] HTTP seam tests drive the router with a fake store, fake Turnstile verifier, and a controllable limiter: create success, each validation code, auth/Turnstile/limit failures leaving the store unchanged, delete ownership boundaries, and short-link rejection. No Postgres, no network.
- [x] Go tests, `go vet`, `gofmt`, and the build pass, with Go and TypeScript types regenerated from the contract.

## Comments

Resolved on `freebuff/community-posts-bbcode`. Added POST/DELETE routes, `CreatePostRequest`, third rate limiter wired at 5/min, validation through `internal/posts`, and tests for auth, Turnstile, limiter, validation codes, slug retry, and ownership.

Rebased onto main after PR #12 removed Turnstile from community writes. Posts now match Comments: session check and post rate limiter only, no Turnstile token in the request or UI.
