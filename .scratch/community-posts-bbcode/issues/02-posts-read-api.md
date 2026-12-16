# 02: Posts table and read API

**What to build:** The Community post storage and the two public read endpoints. A reader can list posts newest first with paging and open a single post by slug, with the author's display name, avatar, and Favourite Team badge, and with `wordCount` / `readingMinutes` computed by the API on read.

A migration creates `posts`: id, author reference to users (ON DELETE CASCADE), unique slug, title, body (raw BBCode, max 8000 characters), nullable reference URL, nullable cover image URL, timestamps. Indexes cover the unique slug and newest-first listing `(created_at DESC, id DESC)`. No reading-time column, no rendered HTML.

The OpenAPI contract gains the post schema and two GET endpoints:

- `GET /api/v1/posts?limit=&offset=` — newest-first list using the existing paging convention (`limit` default 20, max 50; response `{items, hasMore, nextOffset}`). Items carry the list fields: slug, title, body (raw BBCode), author, reference URL, cover image URL, `wordCount`, `readingMinutes`, `createdAt`.
- `GET /api/v1/posts/{slug}` — single post; 404 when missing.

`wordCount` and `readingMinutes` come from `internal/posts` on every read. Both GET routes are added to the public cacheable route list and receive the existing public Cache-Control policy; errors stay private.

The read path is a thin imperative shell: handler calls queries, maps rows to API types through the pure rules, and writes the response. No validation rules of its own.

**Blocked by:** 01 (post rules — functional core).

**Status:** resolved

- [x] A migration creates `posts` with the fields, foreign key, unique slug, and indexes above; sqlc queries cover list (limit/offset, newest first) and get by slug.
- [x] `GET /api/v1/posts` returns newest-first items with `hasMore` / `nextOffset` matching the Article list shape, and enforces the `limit` default/max and offset bounds.
- [x] `GET /api/v1/posts/{slug}` returns the post with author identity and badge data; an unknown slug returns 404.
- [x] Every post JSON includes `wordCount` and `readingMinutes` computed by `internal/posts`; a post with Thai body gets a non-zero count consistent with the shared rule.
- [x] Both GET routes get the public Cache-Control header and error responses stay `private, no-store`; cache-header tests cover the new routes.
- [x] HTTP seam tests drive the router with a fake store: list paging shape, newest-first order, single get, 404, cache headers, computed word count. No Postgres, no network.
- [x] Go tests, `go vet`, `gofmt`, and the build pass, with Go and TypeScript types regenerated from the contract.

## Comments

Resolved on `freebuff/community-posts-bbcode`. Added `00007_posts.sql`, `posts.sql` queries, `Post`/`PostListResponse` schemas, GET handlers, and the two public cache routes; tests cover order, paging, the 50-item cap, 404, word count, and cache headers.
