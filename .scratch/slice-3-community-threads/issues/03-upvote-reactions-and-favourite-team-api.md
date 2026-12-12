# 03: Upvote reactions and favourite team API

**What to build:** The second community write surface: a signed-in reader upvotes (and withdraws the upvote from) an Article or a match, and optionally records a favourite Team that later renders beside their name. One upvote per user per target, however often the button is pressed.

A `reactions` table stores the user, a kind constrained to the single `upvote` value this slice ships, and exactly one target (Article or match, same check-constraint shape as comments), unique per (user, kind, target). The contract gains symmetric reaction endpoints for an Article slug and a match ID: setting the upvote is an idempotent upsert, withdrawing is an idempotent delete, and each returns the target's resulting count and the viewer's state so the client never has to guess. Counts also appear on the thread payloads from ticket 02. Unsigned-out writes return 401; unknown targets 404; reads of counts need no session.

Favourite team is set or cleared through a "my profile" write on the signed-in user: the Team must exist in the existing teams table, clearing restores the no-badge state, and the who-am-I read reflects the change. Because the picker UI (ticket 06) needs a vocabulary of Teams, this ticket also adds a simple teams list read (identity, name, short name, crest) ordered by name — the competitions list alone does not expose Teams.

**Blocked by:** 01 (users, Google sign-in, and session). Runs independently of 02, though both extend the same contract, so landings should be sequenced to avoid regenerating over each other.

**Status:** resolved

- [x] A migration creates `reactions` with user reference, a kind constrained to `upvote`, exactly one of Article/match target under a check constraint, uniqueness per (user, kind, target), and an index supporting per-target counts.
- [x] Setting an upvote on an Article or a match creates exactly one reaction row; repeating the call succeeds without duplicating; withdrawing removes it and is idempotent when already withdrawn.
- [x] Each reaction write returns the target's resulting count and the viewer's upvoted state, and the thread list payload carries the same count per target.
- [x] Unauthenticated reaction writes return 401; unknown Article or match targets return 404; counts are readable anonymously.
- [x] A signed-in user can set their favourite Team to an existing team and clear it back to unset; the who-am-I read and the author/badge fields on comment payloads reflect both transitions.
- [x] Setting a favourite Team that does not exist is rejected and leaves the previous value untouched.
- [x] A teams list read returns every stored team (identity, name, short name, crest) ordered by name for the picker UI.
- [x] Tests drive the router with a fake store and fake session: idempotent set/withdraw for both target kinds, count and viewer-state correctness, 401/404 boundaries, favourite-team set/clear/invalid, and teams list shape. No database, no network.
- [x] Go tests, `go vet`, `gofmt`, and the build pass, with Go and TypeScript types regenerated from the contract.

## Comments

Resolved by f5c928f and eea4aff; withdraw-ungating fix in 3784c2f (see /tmp/newsstand-slice3/fixes-report.md).
