# 03: Manage Animal Avatar from the Article/match discussion

**What to build:** A signed-in User can choose, re-roll, and reset their Animal Avatar from the profile controls in the Article and match discussion, beside the display name and favourite Team editor. Saving or resetting updates the User's own Comments in the open thread and the shared navigation immediately, using the same behaviour as the Community profile card.

**Blocked by:** 01 — Choose and reset Animal Avatar from the Community profile card; 02 — Animal Avatars beside Comments and Posts.

**Status:** ready-for-agent

- [ ] The discussion profile controls expose the same display name, Random, save, and Reset actions as the Community profile card.
- [ ] The avatar shown beside the signed-in User's own Comments in the open thread updates after save or reset without a full page reload.
- [ ] The shared navigation updates after save or reset in the discussion via the same cross-island refresh used by the Community profile card, not by invalidating only the discussion's own query client.
- [ ] Re-rolling keeps the display name and favourite Team unchanged.
- [ ] Reset returns the User to the Google profile picture and clears the avatar on their own Comments in the thread.
- [ ] A failed save leaves the previously saved avatar and thread state intact.
- [ ] Signed-out readers in the discussion see the existing sign-in prompt instead of the avatar controls.
- [ ] Web lint and typecheck pass with no duplicate avatar-generation logic added.
