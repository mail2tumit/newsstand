# 02 - Frontend: display name editor component

Status: ready-for-agent

## Goal

Let signed-in users view and edit their display name from the community page.

## Tasks

- Add `setDisplayName` client function.
- Create `DisplayNameEditor` component (view + edit + save/cancel).
- Render it in `community-section.tsx`.

## Acceptance

- `pnpm typecheck`, `pnpm lint`, `pnpm build` pass.
- Editing name updates the shown name via query cache.

## Comments

Implemented and validated. Build passes.
