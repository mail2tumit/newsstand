# 01: Post rules — functional core (word count, slug, BBCode URL validation)

**What to build:** The pure rules for Community posts in a new `internal/posts` package, with no HTTP, no database, and no clock. Everything here is a deterministic function of its input, so the HTTP layer and the web can both lean on it and tests need no fakes.

The package owns four rules:

- **Word count and reading time.** `WordCount(text string) int` strips BBCode tags and counts words by the shared rule: each whitespace-separated token containing at least one letter or digit outside the Thai block (U+0E00–U+0E7F) counts as 1; Thai base characters (U+0E01–U+0E30, U+0E32–U+0E33, U+0E40–U+0E46, U+0E4F–U+0E5B) count as words at ceil(count / 4); total = Latin/other tokens + Thai words. `ReadingMinutes(words int) int` is `max(1, ceil(words/200))` for a non-empty body and 0 for empty.
- **Slug.** `Slugify(title string) string` keeps lowercase ASCII letters and digits, single hyphens, max 60 characters, trimmed; an empty result becomes `post` (for Thai-only titles). `SlugWithSuffix(slug string, attempt int) string` appends `-<6-char lowercase base32 random suffix>` on attempt 1 and avoids collisions on retry (the core takes randomness from the caller or exposes a pure suffix helper, so the random source is injected, not global). This package must not import the Article slug helper.
- **BBCode validation.** Parse the fixed subset and report every URL that fails: non-http(s) (`invalid_url`), embed URLs outside the allowlist (`invalid_embed_url`), and malformed video tags such as `[youtube][/youtube]` (`invalid_body`). Allowlists:
  - YouTube: hosts `youtube.com`, `www.youtube.com`, `m.youtube.com`, `youtu.be`; `/watch?v=<id>`, `/shorts/<id>`, `/embed/<id>`, `youtu.be/<id>`, or a bare 11-character id.
  - TikTok: hosts `tiktok.com`, `www.tiktok.com`, `m.tiktok.com`; path must contain `/video/<numeric id>`.
  - Facebook Reel: hosts `facebook.com`, `www.facebook.com`, `m.facebook.com`; path `/reel/<id>` or `/<page>/videos/<id>`.
  - Short links (`vt.tiktok.com`, `vm.tiktok.com`, `fb.watch`) are rejected with `invalid_embed_url` and a reason the caller can turn into the "paste the full video URL" message. The server never fetches any URL.
  - Embed URLs are constructed from the extracted id / canonical URL by pure helpers (`YouTubeEmbedURL`, `TikTokEmbedURL`, `FacebookEmbedURL`), never copied from user input.
- **Validation result.** A single pure shape describing the first failure with its error code and a flag when the failure is a rejected short link, so HTTP handlers map it to a response without re-deriving rules.

The canonical word-count test vectors live here. The web copy of the rule is checked against the same vectors.

**Blocked by:** nothing.

**Status:** resolved

- [x] `internal/posts` exists with no dependency on HTTP, SQL, the clock, or the Article package.
- [x] `WordCount` follows the shared rule for English, Thai with no spaces, mixed Thai + English, text with BBCode tags stripped, and punctuation-only tokens.
- [x] `ReadingMinutes` returns 0 for 0 words and `max(1, ceil(words/200))` otherwise.
- [x] `Slugify` handles ASCII titles, Thai-only titles (falls back to `post`), trailing separators, and the 60-character cap; the suffix helper is deterministic for a given random input and collision retry is covered.
- [x] BBCode URL validation accepts each platform's canonical forms, rejects short links with a distinct flag, rejects non-http(s) URLs, and rejects malformed video tags.
- [x] Embed URL helpers build iframe sources from extracted ids only.
- [x] Table tests cover the word-count vectors, slug cases, and every allowlist accept/reject case. No database, no network.
- [x] Go tests, `go vet`, `gofmt`, and the build pass.

## Comments

Resolved on `freebuff/community-posts-bbcode`. `internal/posts` holds word count/reading time, slug helpers with injected randomness, BBCode URL allowlists, and embed URL builders; table tests cover all vectors.
