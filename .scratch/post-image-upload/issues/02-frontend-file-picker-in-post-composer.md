# 02 - Frontend: file picker + preview in post composer

Status: ready-for-agent

## Goal

Let the author pick an image file, upload it, and use the returned URL as the post cover.

## Tasks

- Add `uploadImage(file)` to `apps/web/src/lib/api/community.ts`.
- In `post-composer.tsx`: replace/augment the URL input with a file input, show preview, upload on select with a loading state, handle errors, fall back to manual URL.
- Disable submit while uploading.

## Acceptance

- Selecting a valid image uploads and fills `imageUrl`.
- Failed upload shows an error and keeps the URL input usable.
- `pnpm typecheck`, `pnpm lint`, `pnpm build` pass.

## Comments

(none yet)