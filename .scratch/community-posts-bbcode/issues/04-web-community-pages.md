# 04: Web shared BBCode parser and Community pages

**What to build:** The reader-facing Community pages and the shared web BBCode module. A reader opens Community from the navigation, sees the newest posts, and opens a post to read it rendered from BBCode. No write UI yet.

- **Shared BBCode module** (web): render, strip tags, word count, reading minutes, and URL helpers for the fixed subset. Renders bold, italic, underline, quote, links (new tab, `noopener noreferrer nofollow`), images (`referrerpolicy="no-referrer"`, `loading="lazy"`), and YouTube/TikTok/Facebook Reel embeds. Escapes all text first; unknown or malformed tags render as plain text. Video embeds use the same allowlists as the Go core, reject short links, and build iframe sources from extracted ids only. Includes a short note that third-party players may set cookies.
- **`/community`** — post list using the list layout from prototype `?variant=A`: one column, horizontal cards with cover thumbnail, title, excerpt with BBCode stripped, author, Favourite Team badge, reading time. "Load more" paging over the list endpoint. A "Write a post" button links to `/community/new`. Renders per request (dynamic), not ISR.
- **`/community/[slug]`** — post detail: cover image, title, author identity and badge, publish date, reading time, rendered body, reference link when present. Renders per request (dynamic), never static/ISR. Unknown slug shows the not-found page. A delete control appears for the author but is wired in ticket 05.
- **Navigation** — a Community link in the site navigation.
- **API client** — typed read functions for the list and detail endpoints from the generated schema.

**Blocked by:** 02 (posts table and read API).

**Status:** resolved

- [x] The shared BBCode module renders the fixed subset safely: all text escaped, unknown/malformed tags plain text, external links open in a new tab with `noopener noreferrer nofollow`, images use `no-referrer` and lazy loading.
- [x] The web parser accepts and rejects the same embed URLs as the Go core (including short links) and builds iframe sources from extracted ids only.
- [x] `/community` lists newest posts with excerpt (BBCode stripped), author, badge, cover thumbnail, and reading time, and supports "load more".
- [x] `/community/[slug]` shows the full post with cover image, rendered body, embedded videos, reference link, author, date, and reading time; unknown slugs show not-found.
- [x] Both pages render per request (dynamic), so a newly added row appears on the next load.
- [x] Navigation has a Community link; the "Write a post" button links to `/community/new`.
- [x] Web typecheck and lint pass. No new test framework added.

## Comments

Resolved on `freebuff/community-posts-bbcode`. Added `lib/bbcode.ts` (mirrors the Go word-count rule and embed allowlists), `listPosts`/`getPost` reads, `/community` with load-more list, `/community/[slug]` with not-found, and the Community nav link. Typecheck and lint pass.
