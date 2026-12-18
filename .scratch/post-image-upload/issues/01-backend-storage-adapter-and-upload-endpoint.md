# 01 - Backend: Neon Object Storage adapter + image upload endpoint

Status: ready-for-agent

## Goal

Accept an uploaded image file, store it in Neon Object Storage, and return a delivery URL.

## Tasks

- Add `internal/storage` package (S3-compatible client for Neon endpoint) with `Upload(ctx, key, contentType, body) (string, error)` returning the public/delivery URL.
- Add `UploadImage` handler: auth required, parse multipart `file`, validate content-type and size (<= 10 MB), generate key `posts/{userId}/{uuid}.{ext}`, upload, return `{url}`.
- Add OpenAPI `POST /api/v1/me/images` + `UploadImageResponse`; regenerate Go/TS types.
- Return 503 when storage is not configured.
- Add env vars: `NEON_STORAGE_ENDPOINT`, `NEON_STORAGE_REGION`, `NEON_STORAGE_BUCKET`, `NEON_STORAGE_ACCESS_KEY_ID`, `NEON_STORAGE_SECRET_ACCESS_KEY`, `IMAGEKIT_URL_ENDPOINT` (optional).
- Wire storage into `Handler` (nil-safe).

## Acceptance

- `POST /api/v1/me/images` with a valid image returns 200 `{url}`.
- Invalid type/size returns 400.
- Unconfigured storage returns 503.
- `go build`, `go vet`, `go test ./...` pass.

## Comments

(none yet)