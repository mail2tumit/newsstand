# Slice 3 — Google OAuth & Community Threads

Status: ready-for-agent
Created: 2026-12-11
Roadmap: `docs/learning-plan.md` → Slice 3

## Problem Statement

Newsstand is read-only. A fan finishes an article or checks a fixture on the
Match Center and has nowhere to react, argue, or ask — the conversation
happens on other platforms, detached from the Article and the match it is
about. There are no users, so there is also no identity to attach a comment
or a vote to, and no way to distinguish a reader from a bot on any future
write path.

The maintainer's problem is the learning goal: this slice is the vehicle for
adding identity and user-generated content safely — server-side OAuth with an
HttpOnly session cookie, authorized writes, bot defense (Turnstile plus a
per-IP rate limiter), and client-side mutations with optimistic updates —
without regressing the anonymous read experience Slices 1 and 2 built.

## Solution

A signed-in reader can comment on an Article or a match and upvote either,
from the article page and the match page. Reading needs no account: threads
and reaction counts are visible to everyone, with viewer-specific state
(whether *you* upvoted, whether a comment *yours* to edit) resolved when a
session cookie is present.

Signing in is Google OAuth handled entirely by the API: the browser is
redirected to Google, returns to a Gin callback, and receives a signed
session token in an HttpOnly cookie that no script — and no browser bundle —
can read. Comments nest exactly one level: a reply attaches to a top-level
comment, and replies cannot themselves be replied to. A signed-in reader can
edit or delete their own comments, toggle an upvote on an Article or a match,
and optionally pick a favourite Team shown as a badge beside their name.

Writes are defended in depth: authentication required, ownership enforced
server-side, Cloudflare Turnstile verified server-side on comment and
reaction writes, and a per-IP rate limiter in Gin bounding write frequency.
All of it stays inside the existing shape — OpenAPI contract generated on
both sides, sqlc queries, Server Components for reading, and small client
islands (TanStack Query) only where mutation happens.

## User Stories

1. As a reader, I want to read comments on an Article without signing in, so that signing in is only ever required when I want to participate.
2. As a reader, I want to read comments on a match without signing in, so that discussion follows both kinds of page Newsstand publishes.
3. As a reader, I want to see how many upvotes an Article or match has before signing in, so that I can tell at a glance what others found worthwhile.
4. As a football fan, I want to sign in with my Google account, so that I do not create another password to remember.
5. As a football fan, I want signing in to take me back to the page I came from, so that the thread I was reading is still in front of me.
6. As a football fan, I want to recognize my signed-in state in the navigation (my name or avatar), so that I know who I am posting as.
7. As a football fan, I want to sign out from the navigation, so that a shared device does not keep posting as me.
8. As a signed-in reader, I want to post a comment on an Article, so that I can join the discussion under the story.
9. As a signed-in reader, I want to post a comment on a match, so that I can react to a fixture or result where other fans are looking.
10. As a signed-in reader, I want to reply to a top-level comment, so that discussion threads instead of flattening into a pile.
11. As a signed-in reader, I want it to be impossible to reply to a reply, so that threads stay one level deep and readable.
12. As a signed-in reader, I want my comment to appear immediately on posting, and to disappear again if the server rejects it, so that the page never shows me participation that did not happen.
13. As a signed-in reader, I want to edit my own comment after posting, so that a typo or a second thought does not strand a mistake under my name.
14. As a signed-in reader, I want to delete my own comment, so that I can withdraw something I no longer want attached to my name.
15. As a signed-in reader, I want to know a comment I deleted takes its replies with it, so that delete never leaves orphaned replies behind.
16. As a signed-in reader, I want to be unable to edit or delete anyone else's comment, so that my words are mine alone to change.
17. As a signed-in reader, I want to upvote an Article, so that I can signal it was worthwhile without writing anything.
18. As a signed-in reader, I want to upvote a match, so that I can signal others should look at it.
19. As a signed-in reader, I want upvoting again to withdraw my upvote, so that my one reaction per target stays a toggle, not a pile-on.
20. As a signed-in reader, I want my upvote state to be shown back to me on reload, so that the toggle reflects the server and not just my optimism.
21. As a signed-in reader, I want only one upvote from me per Article or match, however many times I click, so that my intent is recorded once.
22. As a signed-in reader, I want to optionally set a favourite Team, so that other readers can see which club I support.
23. As a reader, I want a favourite-Team badge beside an author's name on their comments, so that I know where a commenter is coming from without opening a profile.
24. As a signed-in reader, I want the sign-in prompt shown where I would comment or upvote while signed out, so that the next step is obvious without a dead end.
25. As a reader, I want a clear message when my session has expired mid-action, so that I can sign in again instead of losing my comment silently.
26. As a reader on a phone, I want threads and actions usable in one column, so that participating on mobile is not a fight.
27. As a reader using a screen reader, I want comments marked up as a list with labelled actions, so that I can follow who said what and act on my own comments without guesswork.
28. As the maintainer, I want the session token unreadable to JavaScript, so that a script on the page can never steal a login.
29. As the maintainer, I want Google client credentials, the session signing secret, and the Turnstile secret to exist only in the API server's environment, so that no secret can reach a browser bundle.
30. As the maintainer, I want a bot that posts without passing Turnstile — or posts too fast from one IP — rejected before it writes anything, so that the community surface does not fill with spam before it has moderation tooling.
31. As the maintainer, I want comments and reactions validated and authorized on the server regardless of what the client sent, so that a crafted request cannot comment as someone else or on a nonexistent target.
32. As the maintainer, I want the app to keep serving articles, matches, and the RSS worker unchanged when Google or Turnstile credentials are absent, so that a clone without secrets still runs and reads normally.
33. As the maintainer, I want a failed OAuth callback, an expired state parameter, or an unverifiable Turnstile token to fail closed with a clear error, so that auth never half-succeeds.
34. As the maintainer, I want auth and community behavior testable with fakes and no network, token, or real Google/Turnstile account in CI, so that the suite stays hermetic like Slices 1 and 2.

## Implementation Decisions

### Scope

- Comments and upvote reactions on Articles and matches, behind Google
  sign-in. Reading threads and counts stays anonymous.
- **One reaction kind this slice: the upvote.** The reactions table carries
  a kind column constrained to that single value, so a second kind later is
  a constraint change, not a redesign — but no other kind is built now.
- Threading is exactly one level deep, per the roadmap. Accounts,
  moderation tooling, notifications, and email are out of scope.

### Identity and session

- Google OAuth 2.0 authorization-code flow, handled entirely by the API:
  a login endpoint redirects to Google with a CSRF `state` value bound to a
  short-lived cookie; the callback validates state, exchanges the code
  server-side, fetches the Google profile server-side, upserts the user,
  and redirects the browser back to the web app origin it came from.
  The return path is carried through the state cookie, never taken from an
  unchecked query parameter.
- A user is identified by Google's stable subject claim, unique in the
  users table. Email, display name, and avatar URL are copied from the
  Google profile at sign-in and refreshed on each sign-in. There are no
  local passwords and no password-reset surface.
- The session is a signed JWT carried in an HttpOnly cookie set by the API
  through the existing `/api/*` rewrite: `HttpOnly`, `SameSite=Lax`,
  `Path=/`, `Secure` whenever the deployment is not local development, and
  a fixed expiry of seven days with no refresh token. A stateless token
  cannot be revoked server-side before expiry; sign-out clears the cookie,
  and that tradeoff is accepted for this slice rather than adding a
  server-side session store.
- Auth is resolved per request from the cookie: reads run with an optional
  viewer (anonymous when absent or invalid), writes require a valid
  session and return 401 otherwise. An expired or malformed cookie on a
  read is treated as anonymous, never as an error page.
- Google client ID/secret, the session signing secret, and the Turnstile
  secret are API-server-only configuration — read in the server process,
  never in the shared/worker configuration and never exposed to the web
  app. Only the Turnstile *site key* (public by design) reaches the browser.
- When Google credentials are absent, the login and callback endpoints
  report sign-in as unavailable (503) with a clear log line, and the rest
  of the API — reads, feed, Match Center — works unchanged, mirroring how
  Slice 2 disables the match sync when its token is unset.

### Data model

- Three tables: `users`, `comments`, `reactions`.
- `users`: Google subject (unique, the identity), email, display name,
  avatar URL, and a nullable favourite-team reference to the existing teams
  table. A user with no favourite team simply shows no badge.
- `comments`: author reference, body, creation and last-edit timestamps,
  an optional parent reference, and exactly one target — an Article or a
  match, never both, never neither (enforced by a check constraint).
  A parent, when present, must be a top-level comment on the same target;
  the service enforces this because a check constraint cannot. Body is
  trimmed and bounded (1–2000 characters) at the API boundary.
  Deleting a top-level comment deletes its direct replies with it;
  deleting a reply deletes only itself. Hard delete, no tombstones.
- `reactions`: user reference, kind, and exactly one target (Article or
  match, same check constraint), unique per (user, kind, target) so a
  repeat upvote updates nothing and a toggle-off removes the row.
- Indexes cover the read paths: comments by target and creation time,
  replies by parent, reactions by target for counts.
- Comments and reactions attach to Articles and matches independently of
  the League label: the decision in Slice 2 to leave League reconciliation
  out of scope still holds, and a comment thread never crosses from an
  Article to the match it may be about.

### Contract and read path

- The OpenAPI contract gains an auth group and a community group, generated
  on both sides as in prior slices; no hand-written duplicate types.
  - Auth: login redirect, OAuth callback, logout, and a "who am I" read
    returning the signed-in user (with favourite team) or 401.
  - Favourite team: set or clear the signed-in user's favourite Team.
  - Comments: list for an Article (by slug) and for a match (by ID) —
    top-level comments newest or oldest first in a stable order owned by
    the API, each with its direct replies, its target's reaction count,
    and viewer-aware fields (author, favourite-team badge, mine flags).
    Create (top-level or reply), edit own, delete own.
  - Reactions: set (upsert) and withdraw (delete) the viewer's upvote on
    an Article or a match, symmetrically, each returning the target's
    resulting count and the viewer's state.
- List endpoints reuse the existing paging bounds (default 20, cap 100,
  shared offset maximum) rather than inventing new ones.
- Unknown Article/match targets 404 on read and write alike; a reply to a
  nonexistent or non-top-level parent, or to a parent on a different
  target, is rejected distinctly from a missing target.
- Article and match pages stay Server Components with the existing
  60-second revalidation for their own content. Community surfaces are
  client islands on those pages: TanStack Query reads the comment thread
  and reaction state, and mutations apply optimistic updates (post,
  reply, edit, delete, upvote toggle, favourite team) with rollback and
  refetch on error. Nothing authenticated is ever served from the ISR
  cache, and mutation requests bypass cache entirely.
- Mutations ride the existing same-origin `/api/*` rewrite, so the cookie
  and the web app share an origin. CSRF defense is the combination of
  `SameSite=Lax`, a JSON content type on every mutation (never a plain
  form post), and the OAuth `state` check on the callback.
- Anonymous visitors see threads, counts, and a sign-in prompt in place of
  the composer and reaction affordances; signed-out reads never 401.

### Bot defense

- Turnstile verification happens server-side on comment creation and on
  reaction writes: the client obtains a token from the widget (site key
  only in the browser), the API verifies it with the secret against
  Cloudflare before any row is written, and failure — invalid token or
  unreachable verifier — fails closed with the write rejected. When no
  Turnstile secret is configured (local development), verification is
  skipped with a warning log line, mirroring Slice 2's missing-token
  posture; that posture must never be the production default.
- A per-IP rate limiter in the API bounds writes independently of ip
  reputation: defaults of 10 comment creations and 60 reaction writes per
  minute per IP, exceeded requests rejected with 429 and a retry hint.
  The limiter is in-process for this slice's single API instance; a
  multi-instance deployment would need a shared store and is out of scope.
- Rate limiting and Turnstile run before authorization-dependent work
  settles: a rejected write creates no comment, no reply, and no reaction.

### Ownership and validation

- Edit and delete are authorized server-side against the comment's author;
  acting on another user's comment is rejected (404 or 403 — one behavior,
  chosen at contract level and pinned by tests) and changes nothing.
- Every write re-validates target existence, parent shape, body bounds,
  and favourite-team existence on the server; the client checks are
  cosmetic only.
- Errors use the existing error envelope and codes style; nothing in a
  response ever echoes the session token, client secret, or Turnstile
  secret.

## Testing Decisions

One primary seam, reused from prior slices, plus one external-calls seam.
Good tests here assert only external behavior — status codes, payloads,
side effects on the fake store, cookie attributes — never implementation
details of handlers, limiter internals, or query-cache mechanics.

- **HTTP seam (primary):** handler tests driving the router with a fake
  store (the Slice 1/2 pattern), a fake Google exchanger/profile provider,
  a fake Turnstile verifier, and a fixed clock. Assert status, payload
  shape, cookie attributes on login/logout, 401/403/404/429 boundaries,
  validation, ordering, viewer-aware fields, and that rejected writes
  changed nothing. No Postgres, no network, no real credentials.
- **External provider seam:** Google token exchange/profile fetch and
  Turnstile siteverify sit behind small injected interfaces over an
  `*http.Client`, tested against `httptest` servers exactly as Slice 2's
  football-data client is — request shape, decoding, and error mapping
  (including verifier-unreachable failing closed). No test contacts
  Google or Cloudflare.
- **Web:** no UI test framework, per Slices 1 and 2. The TanStack Query
  layer stays a thin typed client over the generated contract; correctness
  is carried by the API tests plus lint, typecheck, and build.

## Out of Scope

- Any reaction kind besides the upvote; commenting on comments as a
  reaction target; reactions on Teams, competitions, or comments.
- Threading deeper than one level; editing a comment's target or parent;
  quoting, mentions, or rich-text/markdown rendering of comment bodies
  (plain text only this slice).
- Moderation tooling: flagging, hiding, banning, admin views, and
  profanity filtering. Turnstile plus rate limiting is the whole bot
  defense here; a human-abuse response is Slice 4+ territory if ever.
- Notifications (new reply, new upvote), email, digest, or activity feeds.
- Full user profiles, following users, and public profile pages. The
  favourite-team badge is the only profile surface.
- More than one favourite Team, and any effect of favourite team on the
  feed or Match Center ordering.
- Non-Google identity providers, local/email-password accounts, account
  linking, and user-initiated account deletion.
- Server-side session revocation, refresh tokens, and multi-instance
  rate limiting (shared limiter store).
- Deploy concerns — real domains, `Secure` cookie rollout, production
  Turnstile/Google app registration — which belong to Slice 4; local
  development credentials only here.
- Reconciling the Article League label with the competitions table, and
  any comment migration between Articles and matches.

## Further Notes

- **Sequencing:** implementation follows Slice 2's remaining issue (match
  sync in the worker) per the learning rhythm in `docs/learning-plan.md`;
  the spec can be written now because Slice 2 issues 01–03 already provide
  the Articles, matches, and Teams this slice attaches to — only the live
  sync is outstanding, and nothing here depends on it.
- **Credentials blockers (implementation is not blocked, verification
  is):** exercising real sign-in end to end needs a Google OAuth client
  registered for local development, and real Turnstile needs a site/secret
  key pair. In `.env.example` these appear as empty, non-secret server-side
  placeholders; tests never need them, mirroring
  `FOOTBALL_DATA_API_TOKEN` in Slice 2.
- **Glossary gap:** `CONTEXT.md` defines no terms for this slice yet.
  *User*, *Comment*, *Reaction*, and *favourite Team* are new domain
  language introduced here; add them to the glossary when the first
  implementation issue lands rather than letting synonyms drift.
- **Why HttpOnly JWTs, not localStorage or a server session:** the
  roadmap's learning goal is precisely this tradeoff — the token is
  invisible to page scripts, SSR and the rewrite proxy need no token
  plumbing, and the cost (no revocation before expiry) is stated openly
  in the session decision above.
- **Why Turnstile may be skipped locally but never silently in
  production:** Slice 2 set the precedent that an unset secret degrades a
  feature loudly instead of crashing the app. Here the degraded feature
  is a security control, so the log line — and the Slice 4 deploy step
  that requires the secret — carry the weight of the exception.
- **Counts are derived, not stored:** reaction and reply counts come from
  the reactions/comments tables at read time. If thread reads ever need
  it, denormalized counters are a later optimization, not a schema now.

