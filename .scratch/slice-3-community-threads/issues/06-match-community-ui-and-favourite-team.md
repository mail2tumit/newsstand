# 06: Match page community UI and favourite-team picker

**What to build:** The second community surface — the same thread, reply, edit/delete, and upvote experience on the match page — plus the one profile action the API already supports but no page exposes yet: choosing a favourite Team. This ticket closes Slice 3.

The match page reuses the article page's community components against the match-keyed endpoints, with identical optimistic behavior, Turnstile-gated posting, signed-out prompts, and honest rollback on failure; its Server Component body, revalidation, and metadata stay as Slice 2 left them. A signed-in reader can also set or clear their favourite Team from a picker fed by the teams list read, see the choice reflected immediately (optimistically, with rollback on error), and see their badge appear beside their name on their own comments across both surfaces. Clearing returns them to the badgeless state everywhere. Signed-out readers see a sign-in prompt in place of the picker, exactly as with the composer.

Closing the slice means proving the whole shape holds together: sections for loading, empty, error, and not-found on the match page behave as first-class states, community lists use list semantics with labelled actions on narrow screens, and earlier slices are untouched — feed, Match Center, health check, RSS ingestion, and match sync all behave as before, signed in or out.

**Blocked by:** 03 (upvote reactions and favourite team API), 05 (article page community UI — components being reused).

**Status:** resolved

- [x] The match page shows its comment thread (with replies and favourite-team badges) and upvote count/state, readable anonymously, reusing the article page's community components against the match endpoints.
- [x] Posting, replying, editing own comments, deleting own comments, and toggling the upvote all work on the match page with the same optimistic update and rollback-on-error behavior as the article page, including Turnstile tokens on gated writes.
- [x] Replies on the match page stop at one level: a reply carries no reply action, matching the API's rejection rules.
- [x] A signed-in reader can pick a favourite Team from the teams list and clear it; the choice applies optimistically, rolls back on failure, and the badge shows or disappears beside their name afterward.
- [x] Signed-out readers see sign-in prompts in place of the composer, reaction action, and favourite-team picker, with sign-in returning them to the match.
- [x] Loading, empty-thread, error-with-retry, and the existing match not-found states all render deliberately, and community content is list markup with descriptive labels that reflows to one column on phones.
- [x] Regression pass: the feed, article pages, `/matches` list, health check, and worker jobs behave identically to before this slice, with and without a session; no secret of any kind appears in the browser bundle or in any client-visible configuration beyond the public Turnstile site key.
- [x] Lint, typecheck, and build pass, and the full Go suite (`go test`, `go vet`, `gofmt`) passes against the regenerated contract types.

## Comments

Resolved by 977c418; picker-clear fix in 3784c2f (see /tmp/newsstand-slice3/fixes-report.md).
