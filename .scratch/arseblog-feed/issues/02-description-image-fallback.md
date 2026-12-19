# 02 - Extract cover image from description HTML

Status: ready-for-agent

## Goal

Give articles from feeds like Arseblog a cover image when the image is embedded
in the RSS `description` HTML and no enclosure/media image exists.

## Tasks

- In `internal/rss`, add a fallback after enclosure/media/thumbnail: find the
  first valid `http(s)` `<img src>` in `description`.
- Decode HTML entities and reject non-HTTP or malformed URLs.
- Keep enclosure/media/thumbnail precedence unchanged.
- Add unit tests for:
  - inline description image when no enclosure image exists
  - audio enclosure ignored, description image used
  - existing enclosure/media image still wins
  - HTML-encoded URL and no-image description
- Add an Arseblog-shaped fixture and an ingest test asserting the stored
  article has the description image and plain-text summary.

## Acceptance

- Arseblog-shaped item stores the first description image as `image_url`.
- Items without any image still store `image_url = NULL`.
- `go build`, `go vet`, `go test ./...` pass.

## Comments

(none yet)
