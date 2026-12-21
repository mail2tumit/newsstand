# 02: Animal Avatars beside Comments and Posts

**What to build:** A reader sees the same Animal Avatar beside a User's Comments and Posts that the User sees in the shared navigation. The author payloads for Comments and Posts carry the nullable hidden suffix, and the existing author badges render through the same avatar helper introduced for the profile card. A User with no saved suffix keeps the existing Google profile picture or no-avatar fallback.

**Blocked by:** 01 — Choose and reset Animal Avatar from the Community profile card.

**Status:** ready-for-agent

- [ ] Comment and Post author payloads include the nullable hidden suffix field on list and detail reads.
- [ ] The author badge for a Comment renders the User's Animal Avatar when a suffix is stored.
- [ ] The author badge for a Post renders the User's Animal Avatar when a suffix is stored.
- [ ] When no suffix is stored, author badges keep the existing Google profile picture behaviour.
- [ ] When neither a Google picture nor a suffix exists, the existing no-avatar fallback remains.
- [ ] The hidden suffix is never rendered as visible text beside a Comment or Post.
- [ ] Author projection tests assert that the suffix reaches the API payload for both Comments and Posts.
- [ ] Generated database code is refreshed from the updated queries.
