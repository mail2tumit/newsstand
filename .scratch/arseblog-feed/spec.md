# Spec: Add Arseblog RSS feed

## Goal

Add Arseblog (`https://arseblog.com/feed/`) as a Source so its posts join the
newest-first feed, and give Arseblog items a cover image when the feed embeds it
inside the item description HTML.

## Context

- Sources are seeded by migration `00003` and refreshed by the worker through a
  generic RSS poller (`internal/ingest` + `internal/rss`).
- The RSS parser reads RSS 2.0 `channel/item` fields and picks images from
  `enclosure`, `media:content`, or `media:thumbnail`.
- Arseblog is RSS 2.0 with 20 items, valid `title`, `link`, `guid`, `pubDate`,
  and HTML `<img src="...">` in `description`. It has no usable image enclosure
  (some items carry an audio enclosure, which is ignored).
- No changes are needed to the worker, API, web app, or schema. Sources are
  data, not code.

## Decisions

1. **Seed Arseblog as a normal Source** in migration `00009`:
   slug `arseblog`, name `Arseblog`, feed URL `https://arseblog.com/feed/`.
   No per-outlet ingestion code.
2. **Extract a description image as a last-resort fallback.** After checking
   enclosure, media:content, and media:thumbnail, parse the first valid
   `http(s)` `<img src>` from `description`. Decode HTML entities and ignore
   invalid or non-HTTP image references.
3. **Keep summaries plain text.** Summary stripping stays unchanged; the raw
   description is used only to find an image.
4. **No changes to the database schema or API contract.**

## Scope

- New goose migration seeding the Arseblog source (reversible).
- `internal/rss` image fallback for inline description images.
- Tests covering Arseblog-style items and image fallback precedence.
- Test fixture modelled on a real Arseblog item.

## Out of scope

- Reddit or football.london feeds (separate follow-up).
- Atom feed support.
- Parsing `content:encoded` or relative image URLs.
- Per-outlet filtering or custom parser plugins.

## Process note

Spec and tickets created before implementation per AGENTS.md.
