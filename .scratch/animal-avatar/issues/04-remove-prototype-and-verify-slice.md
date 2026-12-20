# 04: Remove throwaway prototype and verify the full slice

**What to build:** Only the real Animal Avatar flow remains in the app. The throwaway prototype route and its variant switcher are removed, the client-side generator dependency stays because the production flow uses it, and the whole feature is verified across API and web checks.

**Blocked by:** 01 — Choose and reset Animal Avatar from the Community profile card; 02 — Animal Avatars beside Comments and Posts; 03 — Manage Animal Avatar from the Article/match discussion.

**Status:** ready-for-agent

- [ ] The throwaway prototype route, its switcher, and any unused prototype-only components are removed from the app.
- [ ] The client-side avatar generator dependency remains because the production avatar helper uses it.
- [ ] No prototype banner, variant URL, or in-memory state indicator is reachable in the running app.
- [ ] API tests pass.
- [ ] Web lint and typecheck pass.
- [ ] The domain glossary describes display name as user-chosen, the Google profile picture as the default avatar, Animal Avatar as the override, and Reset as the return to the Google picture.
- [ ] The implemented behaviour matches the prototype decision: display name plus a hidden stored suffix, with the suffix never shown to the User.
