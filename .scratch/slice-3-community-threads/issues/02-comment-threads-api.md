# 02: Comment threads API

**What to build:** The commenting backend for both Articles and matches: a signed-in reader posts a top-level comment or a one-level reply, reads the thread on either target, and edits or deletes their own comments — with ownership and thread shape enforced on the server no matter what the client sent.

A `comments` table stores the author, a trimmed body bounded to 1–2000 characters, creation and last-edit timestamps, an optional parent, and exactly one target: an Article or a match, enforced by a check constraint so a comment can never attach to both or neither. The contract gains symmetric thread endpoints for an Article (by slug) and a match (by ID): list returns top-level comments in a stable API-owned order, each carrying its direct replies, author identity, favourite-team badge data, and viewer-aware flags (mine, editable) resolved from the optional session; create accepts a top-level body or a reply whose parent must be a top-level comment on the same target — a reply to a reply, a missing parent, or a parent on a different target is rejected distinctly from a missing target. Reads need no session and never 401; unknown targets 404 on reads and writes alike.

Edit and delete are owner-only: acting on another user's comment returns 403 (comments are publicly readable, so existence is no secret) and changes nothing. Deleting a top-level comment deletes its direct replies with it; deleting a reply deletes only itself. Anonymous writes return 401. List paging reuses the existing bounds (default 20, cap 100, shared offset maximum). This ticket is the authenticated write path before bot defense arrives in ticket 04 — nothing here is public-facing until the slice completes.

**Blocked by:** 01 (users, Google sign-in, and session).

**Status:** resolved

- [x] A migration creates `comments` with an author reference, bounded body, timestamps, an optional self-referencing parent, and exactly one of Article/match target under a check constraint, plus indexes for thread reads by target and by parent.
- [x] The thread list for an Article slug and for a match ID returns top-level comments in a stable order with direct replies nested, author name/avatar, favourite-team badge data, and body bound rejections (empty or over 2000 characters after trimming) on create and edit.
- [x] An unauthenticated create, edit, or delete returns 401; an authenticated reader can create a top-level comment and a reply on either target kind.
- [x] Creating a reply validates the parent server-side: nonexistent parent, a parent that is itself a reply, and a parent on a different target are each rejected, and no row is written.
- [x] Unknown Article or match targets return 404 on list and create; nothing is written against a missing target.
- [x] Only the author can edit a comment (body updates, edit timestamp moves) or delete it; another signed-in user's attempt returns 403 and leaves the row untouched.
- [x] Deleting a top-level comment also deletes its direct replies; deleting a reply leaves its parent and siblings intact.
- [x] Viewer-aware fields are correct: the author sees `mine` on their own comments, anonymous readers never do, and an expired session reads as anonymous rather than erroring.
- [x] Tests drive the router with a fake store and a fake session: thread shape and ordering for both target kinds, reply-shape rejections, 401/403/404 boundaries, validation, delete cascade, and that every rejected write changed nothing. No database, no network.
- [x] Go tests, `go vet`, `gofmt`, and the build pass, with Go and TypeScript types regenerated from the contract.

## Comments

Resolved by f5c928f and eea4aff; target refactor in 3784c2f (see /tmp/newsstand-slice3/fixes-report.md).
