# Spec: Social registration (Google first) + editable display name

## Goal

Let readers register and sign in with a social provider, starting with Google, and let them set their own display name (instead of always using the name from their Google profile).

## Context

- Existing auth: Google OAuth → HttpOnly JWT session cookie; `users` table keyed by `google_subject`.
- Existing behaviour: `UpsertUserByGoogleSubject` overwrote `display_name`, `email`, `avatar_url` with Google values on every login.
- Glossary (`CONTEXT.md`) stated display name and avatar come from the Google profile.

## Decisions (from grilling)

1. **Provider scope**: Google-only for now; keep `google_subject` column. No multi-provider schema yet.
2. **Name editability**: editable at any time via `PUT /api/v1/me/display-name` (not only at registration).
3. **Login repeat**: do not overwrite a user-chosen `display_name` on repeat Google login; update `email` and `avatar_url` only.
4. **Avatar**: stays from Google (read-only) in this slice; no upload storage.
5. **Name rules**: 2–32 characters after trim; not required to be unique.
6. **UX**: no forced onboarding step; account created on first Google sign-in using Google's name as default.
7. **Register vs sign in**: single Google flow; account created automatically on first login.
8. **Glossary**: updated so User has a user-chosen display name (default from Google profile) and a Google-sourced avatar.

## Scope (implemented)

### Backend
- `apps/api/db/queries/community.sql`: `UpsertUserByGoogleSubject` no longer sets `display_name` on conflict; added `SetDisplayName`.
- `apps/api/internal/http/handler.go`: `SetDisplayName` added to `CommunityStore`.
- `apps/api/internal/http/auth_handlers.go`: handler `SetDisplayName` with validation, returns `CurrentUser`.
- `contracts/openapi.yaml`: endpoint + `SetDisplayNameRequest` schema; regenerated `openapi.gen.go` and web `schema.d.ts`.

### Frontend
- `apps/web/src/lib/api/community.ts`: `setDisplayName`.
- `apps/web/src/components/community/display-name-editor.tsx`: editor component.
- `apps/web/src/components/community/community-section.tsx`: renders the editor.

### Domain docs
- `CONTEXT.md`: User definition updated.

## Out of scope
- Multi-provider identity table.
- Avatar upload / editable avatar.
- Forced registration/onboarding screen.
- Production verification of a real post (tracked separately).

## Process note (must follow every time)

- Always run `/to-spec` before implementation to create this spec.
- Always run `/to-tickets` before implementation to create numbered issues under `.scratch/<feature>/issues/`.
- Do not start coding until both exist.
- This spec was backfilled after the fact; treat as a reminder, not a precedent.

## Status

Implemented. No migration required (schema unchanged). Tests and build pass.
