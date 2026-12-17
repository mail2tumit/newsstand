# 01 - Backend: preserve display_name on repeat login + SetDisplayName endpoint

Status: ready-for-agent

## Goal

Stop overwriting a user-chosen display name on repeat Google login, and add an endpoint to set it.

## Tasks

- Update `UpsertUserByGoogleSubject` so conflict updates email + avatar_url only.
- Add `SetDisplayName` query.
- Add `SetDisplayName` to `CommunityStore` interface and stub.
- Add OpenAPI endpoint `PUT /api/v1/me/display-name` + `SetDisplayNameRequest`.
- Implement handler `SetDisplayName` with 2–32 char validation.
- Regenerate Go and TS types.

## Acceptance

- Repeat Google login keeps the chosen name.
- `PUT /api/v1/me/display-name` returns updated `CurrentUser`.
- `go test ./...` passes.

## Comments

Implemented and validated. Tests pass.
