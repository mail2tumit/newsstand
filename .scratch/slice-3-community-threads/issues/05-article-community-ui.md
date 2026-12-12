# 05: Article page community UI

**What to build:** The reader-facing community surface on the article page — the slice's first end-to-end vertical slice through the browser. A signed-in reader reads the thread under an Article, posts, replies, edits and deletes their own words, and upvotes, with every action reflected immediately and rolled back visibly if the server says no.

The article page keeps its Server Component body and 60-second revalidation; below it, a client island owns community state through TanStack Query: thread read, reaction count/state, and the signed-in identity from the who-am-I read. The composer, reply affordance, edit/delete controls on the reader's own comments, and the upvote toggle all issue mutations — through the existing same-origin API rewrite, carrying the session cookie — with optimistic updates for posting, replying, editing, deleting, and toggling, rolling back and refetching on error so the page never shows participation the server rejected. Posting flows obtain a Turnstile token from the widget (site key only) and attach it to the write. Signed-out readers see the thread and counts with a sign-in prompt in place of composer and actions; sign-in returns them to the article. A session that expires mid-action surfaces a clear sign-in-again message rather than a silent failure.

The shared navigation gains the auth state: sign-in link when signed out, the reader's name/avatar and sign-out when signed in, reachable by keyboard and screen reader like the existing links. Loading, empty-thread, and error-with-retry states are deliberate. The thread is a list with labelled actions and author badges (favourite-Team badge included when present); layout reflows to one column on phones. Nothing authenticated is cached by the page's revalidation.

**Blocked by:** 02 (comment threads API), 04 (bot defense). Favourite-team badge data arrives via 03's payloads, transitively.

**Status:** resolved

- [x] TanStack Query is installed and provided for the community islands only; the article body stays a Server Component with its existing revalidation and metadata untouched.
- [x] The article page shows the comment thread (top-level comments with nested replies, author names, and favourite-team badges where present) and the upvote count/state, readable without signing in.
- [x] A signed-in reader can post a top-level comment and a reply (one level only — replies have no reply action), and each appears immediately, then reconciles with the server response.
- [x] Posting obtains a Turnstile token client-side and sends it with the write; a rejected post shows an error, removes the optimistic comment, and loses none of the reader's typed text.
- [x] A reader can edit and delete their own comments from the UI, see the change optimistically, and see it restored with an error if the server rejects it; nobody else's comments show edit/delete controls.
- [x] The upvote toggle updates count and pressed state optimistically, withdraws on second press, and rolls back on failure.
- [x] Signed-out readers see threads and counts plus a sign-in prompt instead of composer/actions; signing in returns to the same article; an expired-session failure tells the reader their session ended and offers sign-in again.
- [x] The shared navigation shows sign-in action when signed out and identity plus sign-out when signed in, with correct current-page semantics and keyboard/screen-reader accessibility.
- [x] Loading, empty-thread ("be the first to comment"), and recoverable error states render deliberately; the thread uses list semantics with descriptive action labels and reflows to one column on narrow screens.
- [x] Lint, typecheck, and build pass; no UI test framework is added, and no authenticated response is served from ISR cache.

## Comments

Resolved by 743d3f0 (plus 5335a7f); withdraw-ungating fix in 3784c2f (see /tmp/newsstand-slice3/fixes-report.md).
