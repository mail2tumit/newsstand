# Spec: Community post cover image upload

## Goal

Let a post author upload a cover image file instead of pasting a URL. Store the bytes in Neon Object Storage (S3-compatible, free tier) and deliver them through ImageKit (CDN + transforms) when configured. Keep the existing `image_url` text field as the source of truth.

## Context

- Posts already carry `image_url TEXT` (migration 00008) and the write path validates it as an http(s) URL (`validateOptionalPostURL`).
- Post composer (`post-composer.tsx`) currently exposes a text input for the URL.
- Neon Object Storage is S3-compatible, 5 GB/project on the free plan, single region, no CDN.
- ImageKit free tier provides CDN + on-the-fly transforms; can pull from an external origin (Neon bucket).

## Decisions

1. **Upload returns a URL; post creation is unchanged.** `POST /api/v1/me/images` accepts a multipart file, stores it, and returns `{url}`. The client then submits the post with `imageUrl` set to that URL. No new table, no migration.
2. **Storage backend**: Neon Object Storage via the S3 API. Configured by env vars (`NEON_STORAGE_*`). If not configured, the endpoint returns 503 and the UI falls back to the URL input.
3. **Delivery URL**: if `IMAGEKIT_URL_ENDPOINT` is set, return an ImageKit URL (`{endpoint}/{key}`); otherwise return the Neon public URL. The DB stores whatever URL the upload returned (single source of truth).
4. **Limits**: images only (`image/jpeg`, `image/png`, `image/webp`, `image/gif`), max 10 MB. Object key: `posts/{userId}/{uuid}.{ext}`.
5. **Bucket**: a single public-read bucket shared by all users; keys are namespaced by user id to avoid collisions.
6. **No avatar upload in this slice** (avatar stays Google-sourced).

## Scope

### Backend
- New storage adapter package `internal/storage` wrapping S3 (aws-sdk-go-v2) against Neon endpoint.
- New handler `UploadImage` on `POST /api/v1/me/images` (multipart), auth required, validation, upload, returns `{url}`.
- OpenAPI: endpoint + `UploadImageResponse` schema; regenerate types.
- Env vars documented in `.env.example` / mise config.

### Frontend
- Post composer: file picker + preview + upload on select, with a loading state and error; keep URL input as fallback.
- Render uses the stored URL (ImageKit transforms optional via query params later).

### Domain docs
- `CONTEXT.md`: note that post cover images may be uploaded to Neon Object Storage and delivered via ImageKit.

## Out of scope

- Avatar upload.
- Image deletion / cleanup on post delete.
- Direct browser-to-storage presigned uploads (server-mediated for now).
- Per-user quotas beyond Neon's 5 GB project limit.

## Process note

Spec and tickets created before implementation per AGENTS.md.