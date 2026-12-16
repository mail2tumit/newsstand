# Community posts with BBCode rich editor

Status: ready-for-agent

## Problem Statement

Newsstand lets readers read Articles from Outlets and discuss them with Comments and Reactions. Readers have no place to publish their own writing — match reports, translations, tactical notes — under their own name. Mixing reader writing into the Feed would blur the line between Outlet reporting and reader opinion, and the existing Comment box is too small and plain for a short article.

## Solution

A new Community surface, separate from the Feed, where a signed-in User can publish a short post:

- a title and a body written in a small, fixed subset of BBCode, edited in a split editor with a toolbar and live preview;
- at most about three minutes to read (max 600 words by a shared word-count rule);
- an optional reference link and an optional cover image (URL, hotlinked);
- optional embeds of short videos from YouTube (including Shorts), TikTok, and Facebook Reels, by canonical URL;
- shown with the author's display name, avatar, and Favourite Team badge, like a Comment;
- deletable by its author.

The Community page lists posts newest first. Each post has its own page. The body is stored as raw BBCode text and rendered by a shared parser; no rendered HTML is stored.

## User Stories

1. As a reader, I want to open a Community page from the navigation, so that I can find reader-written posts.
2. As a reader, I want to see the newest posts first, so that I can catch up on recent writing.
3. As a reader, I want each list entry to show the title, an excerpt, the author name, the Favourite Team badge, the cover thumbnail if present, and the reading time, so that I can choose what to read.
4. As a reader, I want to open a post page, so that I can read the full post.
5. As a reader, I want the post body to render bold, italic, underline, quotes, links, images, and video embeds, so that the writing looks clean and readable.
6. As a reader, I want external links to open in a new tab safely, so that I do not lose my place and the site is not exposed to link abuse.
7. As a reader, I want to see the author's display name, avatar, and Favourite Team badge on a post, so that I know who wrote it.
8. As a reader, I want to see the reference link when the author added one, so that I can check the source.
9. As a reader, I want to see the cover image when the author added one, so that the post is easier to scan.
10. As a reader, I want to see the reading time on the list and on the post page, so that I know how long it takes.
11. As a reader, I want a deleted or unknown post to show a not-found page, so that dead links are clear.
12. As a signed-in User, I want a "Write a post" action on the Community page, so that I can start writing.
13. As a signed-in User, I want a composer with the BBCode source on the left and a live preview on the right, so that I can see the result as I write.
14. As a signed-in User on a small screen, I want a Source / Preview tab switch, so that the editor works on a phone.
15. As a signed-in User, I want toolbar buttons for bold, italic, underline, link, image, quote, YouTube, TikTok, and Reel, so that I do not have to remember the tags.
16. As a signed-in User, I want toolbar buttons to wrap my selection or insert a placeholder at the cursor, so that editing is fast.
17. As a signed-in User, I want a live word counter and reading-time estimate, so that I stay under the 600-word limit.
18. As a signed-in User, I want a clear warning when I go over 600 words, so that I can trim before publishing.
19. As a signed-in User, I want optional fields for a reference link and a cover image, so that I can add context without clutter.
20. As a signed-in User, I want the publish button to be disabled while the request is in flight, so that I do not post twice.
21. As a signed-in User, I want to land on my new post page after publishing, so that I can see it live right away.
22. As a signed-in User, I want clear error messages when the title is missing, the body is empty, the post is too long, or a URL is not allowed, so that I know how to fix it.
23. As a signed-in User, I want a message telling me to paste the full video URL when I use a short link, so that I know what to do.
24. As a signed-in User, I want to delete my own post from the post page, so that I can remove it.
25. As a signed-in User, I want to be asked to confirm before deleting, so that I do not delete by mistake.
26. As a signed-in User, I want a deleted post to disappear from the list and return not-found, so that removal is complete.
27. As a signed-out reader, I want the composer to prompt me to sign in, so that I know publishing needs an account.
28. As a signed-out reader, I want to read all posts without signing in, so that Community is open to everyone.
29. As a signed-out reader, I want the API to reject a create without a session, so that the rule is enforced on the server.
30. As a reader, I want the API to reject a create without a valid Turnstile token, so that bots cannot spam posts.
31. As a reader, I want the API to rate-limit creates and deletes per IP, so that spam and abuse are limited.
32. As a reader, I want the API to reject URLs outside the embed allowlist, so that only trusted video hosts are embedded.
33. As a reader, I want malformed or unknown BBCode to render as plain text, so that no markup can be injected.
34. As a reader, I want the server to escape all user text before applying tags, so that scripts cannot run.
35. As a reader, I want the server to validate the body independently of the browser, so that limits hold even if the client is bypassed.
36. As a reader, I want the API to return the word count and reading time with every post, so that the web shows one consistent value.
37. As a reader, I want the Community list to be paged with "load more", so that the page stays fast as posts grow.
38. As a reader, I want the Community list to show a new post immediately after publish, so that I do not have to wait for a cache.
39. As a reader, I want a new post page to load immediately after publish, so that I never see a false not-found.
40. As a reader, I want the Community list and post pages to be publicly cacheable for a short time, so that repeat reads are fast.
41. As a reader, I want images in posts to load lazily and send no referrer, so that pages stay light and leak less.
42. As a reader, I want a note near video embeds that third-party players may set cookies, so that I understand the privacy trade-off.
43. As a reader, I want a Thai-only title to still get a working URL, so that Thai posts can be shared.
44. As a reader, I want two posts with the same title to get different URLs, so that neither overwrites the other.
45. As a reader, I want Thai text to count toward the word limit and reading time, so that Thai posts cannot bypass the limit.
46. As a reader, I want mixed Thai and English text to count fairly, so that the limit is the same for both languages.
47. As a reader, I want BBCode tags not to count as words, so that formatting does not eat my word budget.
48. As a reader, I want a post with only formatting or whitespace to be rejected, so that empty posts cannot be published.
49. As a reader, I want the list to show an excerpt with BBCode stripped, so that raw tags do not appear in the preview.
50. As a reader, I want the post page to show the cover image at the top when present, so that the post looks complete.
51. As a reader, I want the post page to show the reference link as a labelled external link, so that I can open the source.
52. As a reader, I want the post page to show the publish date, so that I know when it was written.
53. As a reader, I want the Community page to keep the same look as the rest of Newsstand, so that it feels part of the site.
54. As a reader, I want the Community page to work on a phone, so that I can read and write on mobile.
55. As a maintainer, I want the word-count rule to be the same in the API and the web, so that the counter and the server agree.
56. As a maintainer, I want the BBCode parser to be shared between the composer preview and the post page, so that preview matches the result.
57. As a maintainer, I want the API to own the reading time, so that there is one source of truth.
58. As a maintainer, I want the post slug helper to be separate from the Article slug helper, so that the two features do not depend on each other.
59. As a maintainer, I want the post routes to follow the existing paging and cache conventions, so that the API stays consistent.
60. As a maintainer, I want the post rate limiter to be its own limiter, so that post traffic does not use up the Comment or Reaction budget.
61. As a maintainer, I want the OpenAPI contract updated and types regenerated, so that the web client stays typed.
62. As a maintainer, I want the new routes covered by the existing cache-header tests, so that cache rules do not regress.
63. As a maintainer, I want the prototype routes to stay throwaway and out of production, so that mock data never ships.
64. As a maintainer, I want the feature to ship without editing posts or admin moderation in this slice, so that the first version stays small.

## Implementation Decisions

### Modules

Architecture follows a functional core / imperative shell split: all rules (word count, reading time, slug, BBCode URL validation, embed URL building) are pure functions in `internal/posts` with no HTTP, SQL, clock, or global randomness; handlers, queries, and the server entrypoint are a thin imperative shell that does I/O and maps results to responses. The web mirrors the same split: the BBCode parser and word-count helpers are pure modules; pages and the composer are the shell.

- **New Go package `internal/posts`** — pure rules for posts, not tied to HTTP or SQL:
  - `WordCount(text string) int` and `ReadingMinutes(words int) int` implementing the shared word-count rule.
  - `Slugify(title string) string` and `SlugWithSuffix(slug string, attempt int) string` for post slugs (separate from the Article slug helper).
  - BBCode parser/validator for the fixed subset: extracts URLs from `[url]`, `[img]`, `[youtube]`, `[tiktok]`, `[reel]` and validates them against the allowlists; reports which tag and URL failed.
- **Go HTTP layer** — new handlers for list, get, create, delete; new `postLimiter` field on the handler; `WithRateLimiters(comments, reactions, posts)` gains a third argument; server wiring adds `ratelimit.New(5, nil)`.
- **Go DB layer** — new migration for the `posts` table and sqlc queries for list (newest first, limit/offset), get by slug, get by id, create, delete.
- **OpenAPI contract** — new paths and schemas; regenerate Go server types and the web TypeScript schema.
- **Web** — shared BBCode parser module (render + strip + word count + reading time + URL helpers), Community list page, composer page, post detail page, navigation link, API client functions for posts.

### Data model

New table `posts`:

- `id` (bigserial primary key)
- `author_id` (FK to users, ON DELETE CASCADE)
- `slug` (text, unique, not null)
- `title` (text, not null)
- `body` (text, not null, raw BBCode, max 8000 characters)
- `reference_url` (text, nullable)
- `image_url` (text, nullable)
- `created_at`, `updated_at` (timestamptz, default now)

Indexes: unique slug; newest-first listing on `(created_at DESC, id DESC)`. No reading-time column and no rendered-HTML column.

### Word count and reading time

One deterministic rule, implemented in Go and mirrored in the web:

1. Remove BBCode tags (`[` … `]` replaced with a space) and trim.
2. Split on whitespace. Each token that contains at least one letter or digit outside the Thai block (U+0E00–U+0E7F) counts as 1 word.
3. Count Thai base characters (U+0E01–U+0E30, U+0E32–U+0E33, U+0E40–U+0E46, U+0E4F–U+0E5B; combining marks and tone marks are not counted). Thai words = ceil(Thai base characters / 4).
4. Total words = Latin/other tokens + Thai words.
5. `readingMinutes = max(1, ceil(wordCount / 200))` for a non-empty body; 0 for an empty body.

The API computes `wordCount` and `readingMinutes` on create and on every read, and returns them in every post JSON. The web displays the API values for published posts and does not recompute them. The composer counter uses the web copy of the rule for live feedback only; the API value is final.

### Slug

- Lowercase ASCII letters and digits from the title, single hyphens, max 60 characters, trimmed.
- If the result is empty (for example a Thai-only title), use `post`.
- Always append `-` plus a 6-character lowercase base32 random suffix (crypto/rand), e.g. `derby-day-from-the-kop-a3f9k2`.
- Retry on unique conflict up to 3 times.

### BBCode subset

| Input | Rendered as |
| --- | --- |
| `[b]text[/b]` | `<strong>` |
| `[i]text[/i]` | `<em>` |
| `[u]text[/u]` | `<u>` |
| `[quote]text[/quote]` | `<blockquote>` |
| `[url=https://…]label[/url]` | `<a>` with `target="_blank"`, `rel="noopener noreferrer nofollow"` |
| `[url]https://…[/url]` | `<a>` with the URL as label |
| `[img]https://…[/img]` | `<img>` (http/https only) |
| `[youtube]URL or id[/youtube]` | YouTube embed iframe |
| `[tiktok]URL[/tiktok]` | TikTok embed iframe |
| `[reel]URL[/reel]` | Facebook video plugin iframe |

- Single newlines become line breaks; blank lines separate paragraphs.
- All user text is HTML-escaped before tags are applied. Unknown or malformed tags render as plain text.
- Images render with `referrerpolicy="no-referrer"` and `loading="lazy"`.

### Embed URL allowlists

- **YouTube:** hosts `youtube.com`, `www.youtube.com`, `m.youtube.com`, `youtu.be`. Accepts `/watch?v=<id>`, `/shorts/<id>`, `/embed/<id>`, `youtu.be/<id>`, or a bare 11-character id. Embed URL is built from the id: `https://www.youtube.com/embed/<id>`.
- **TikTok:** hosts `tiktok.com`, `www.tiktok.com`, `m.tiktok.com`. Path must contain `/video/<numeric id>`. Embed URL is built from the id: `https://www.tiktok.com/embed/v2/<id>`.
- **Facebook Reel:** hosts `facebook.com`, `www.facebook.com`, `m.facebook.com`. Path must be `/reel/<id>` or `/<page>/videos/<id>`. Embed URL is `https://www.facebook.com/plugins/video.php?href=<encoded canonical URL>&show_text=false`.
- **Short links are rejected, not resolved:** `vt.tiktok.com`, `vm.tiktok.com`, `fb.watch`, and other redirect links fail with `invalid_embed_url` and a message telling the user to paste the full video URL. The server never fetches user URLs.
- The iframe `src` is always built from the extracted id or canonical URL, never copied from user input.
- A URL inside a video tag that fails the allowlist fails the whole create with `invalid_embed_url`. A video tag without a URL is rejected with `invalid_body`.

### Validation

- Title: 1–200 characters.
- Body: non-empty, max 600 words by the shared rule, max 8000 characters.
- Reference URL and cover image URL: optional, absolute `http`/`https`, max 2048 characters.
- Server-side BBCode validation runs on create and rejects non-http(s) URLs (`invalid_url`), URLs outside the allowlist (`invalid_embed_url`), and malformed video tags (`invalid_body`).
- Error codes: `invalid_title`, `invalid_body`, `post_too_long`, `invalid_url`, `invalid_embed_url`, `invalid_reference_url`, `invalid_image_url`.

### API contract

- `GET /api/v1/posts?limit=&offset=` — newest-first list. Uses the existing paging convention: `limit` default 20, max 50; response `{items, hasMore, nextOffset}`.
- `GET /api/v1/posts/{slug}` — single post; 404 when missing.
- `POST /api/v1/posts` — create. Requires sign-in, Turnstile verification (existing `gateWrite`), and the post rate limiter. Returns 201 with the created post.
- `DELETE /api/v1/posts/{id}` — delete own post. Requires sign-in and the post rate limiter; no Turnstile (same as deleting a Comment). 204 on success, 403 for another User's post, 404 when missing. Hard delete.
- Post JSON includes the raw BBCode body, `wordCount`, `readingMinutes`, author (display name, avatar, Favourite Team badge), `referenceUrl`, `imageUrl`, `slug`, `createdAt`. It carries no viewer-specific field, so the GET routes stay publicly cacheable; the web derives ownership by comparing `author.id` with the signed-in user.
- New GET routes are added to the public cacheable route list and get the existing public Cache-Control policy (`public, max-age=60, stale-while-revalidate=60`). Writes and errors stay `private, no-store`.

### Web UI

- **`/community`** — post list using the Variant A list layout (one column, horizontal cards with cover thumbnail), a "Write a post" button, and "load more" paging. Renders per request (dynamic), not ISR, so new and deleted posts show on the next load.
- **`/community/new`** — composer using the Variant B editor (source + toolbar left, live preview right; Source / Preview tabs on small screens). Signed-out state shows a sign-in prompt. On success, navigate to `/community/[slug]`.
- **`/community/[slug]`** — post detail rendering BBCode, cover image, reference link, author, date, reading time, and a delete control for the author (shown when the signed-in user matches the post author). Renders per request (dynamic), never static/ISR, so a just-published slug never 404s.
- Navigation link to Community.
- The shared web BBCode parser is used by both the composer preview and the post detail page.
- Video embed area carries a short note that third-party players may set cookies.

### Prototype

- The throwaway prototypes at `/prototype/community` (list layout Variant A chosen) and `/prototype/community-editor` (Variant B chosen) settled the UI direction. They use mock data, do not touch the API or database, and are not production code.
- They were not updated for the v2 fixes (Thai word count, short-link rejection).

## Testing Decisions

- **Good tests check external behavior, not implementation details.** They assert on HTTP status, response JSON, and rendered HTML or parser output, not on internal helper calls.
- **Primary seam: the HTTP API router with a stub store.** This is the highest existing seam and the same one the Comment and Reaction tests use. It covers create, list, get, delete, auth, Turnstile, rate limiting, validation errors, paging shape, cache headers, and the returned `wordCount`/`readingMinutes`.
- **Secondary seam: pure functions in `internal/posts`.** Table tests for the word-count rule (English, Thai with no spaces, mixed Thai + English, BBCode tags stripped, punctuation-only tokens), the slug helper (ASCII title, Thai-only title, collision suffix), and BBCode URL validation (each platform's accepted forms, short links rejected, non-http(s) rejected, malformed tags). Prior art: the Article slug and League tests.
- **Shared test vectors:** the Go word-count tests hold the canonical vectors; the web copy of the rule is checked against the same vectors in the composer's manual check and by keeping the two implementations side by side in review.
- **Web has no test runner in this repo.** Do not add a new test framework for this slice. The web side is checked by typecheck and lint, and the parser behavior is mirrored by the Go validation tests.
- **Cache-header tests:** extend the existing public-route cache-header tests to cover the two new GET routes and confirm writes and errors stay private.
- **No tests against a real database or real Cloudflare/Turnstile.** Use the existing stub store and the existing Turnstile test hooks.

## Out of Scope

- Editing a post after publish.
- Replies or discussion on posts.
- File uploads for images or videos (URLs only; cover image is hotlinked).
- Admin or moderator moderation (no admin role exists in the schema yet).
- Resolving short video links (`vt.tiktok.com`, `vm.tiktok.com`, `fb.watch`).
- Click-to-load for video embeds.
- Image proxy for reader-tracking protection.
- BBCode in Comments.
- Mixing posts into the Article Feed.
- Committing or shipping the prototype routes.

## Further Notes

- Open questions still to settle before or during build:
  - Cover image: hotlink now, or add hosted uploads later? (Hotlink assumed for this slice.)
  - Click-to-load for video embeds to avoid third-party cookies on page load?
  - Should posts support editing after publish later, and does that change the storage or slug rules?
  - Admin/moderator moderation: is a report button or an admin delete needed before launch?
  - Should the UI auto-resolve YouTube/TikTok URLs pasted into a video popover into the right tag, or keep one explicit button per platform?
- The API's 60-second public cache can delay list freshness by up to 60 seconds in a shared cache. The web list page itself is dynamic. Accepted.
- Arbitrary image hosts remain a reader-tracking vector. `referrerpolicy="no-referrer"` and `loading="lazy"` reduce it; an image proxy is a possible follow-up.
- No production code has been written yet. Implementation starts only after explicit confirmation, on a branch named `<model-slug>/community-posts-bbcode` derived from `PI_MODEL`.
- Issue tickets: `issues/01-post-rules-functional-core.md` through `issues/05-web-composer-and-delete.md`.
