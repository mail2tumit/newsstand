# 01: Choose and reset Animal Avatar from the Community profile card

**What to build:** A signed-in User can manage their Animal Avatar where they edit their display name on the Community page. They may type a display name, re-roll a hidden random suffix with a Random action, save to replace their Google profile picture with an Animal Avatar, and Reset to return to the Google profile picture. The saved suffix persists across reloads and repeat Google sign-in, and the chosen avatar appears in the shared navigation. This slice establishes the complete path: persistence, one authenticated write, the signed-in User payload, the client-side generator helper, the profile UI, and handler tests.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] A nullable hidden suffix is stored on the User record without overwriting the Google profile picture URL or the chosen display name.
- [ ] Repeat Google sign-in leaves the stored suffix and the chosen display name unchanged.
- [ ] An authenticated write sets the suffix to a non-empty string of at most 64 characters, or clears it when given null.
- [ ] The write rejects malformed JSON, empty or over-long suffixes, and unauthenticated callers with the same error shape as existing profile writes.
- [ ] The write returns the updated signed-in User, including the nullable suffix field.
- [ ] The web app composes the generator seed from the User's chosen display name plus the stored hidden suffix; the suffix itself is never displayed as text.
- [ ] With no suffix saved, the Google profile picture is shown; with a suffix saved, the generated Animal Avatar is shown instead.
- [ ] Random generates a new suffix without changing the display name, and saving it changes the Animal Avatar.
- [ ] Reset clears the suffix and restores the Google profile picture without clearing the display name or favourite Team.
- [ ] Changing the display name leaves the suffix in place, so the Animal Avatar changes with the name.
- [ ] The shared navigation reflects the saved or reset avatar after the write settles, using the same cross-island refresh approach already used after a display-name save.
- [ ] Signed-out readers see the existing sign-in prompt instead of the avatar controls.
- [ ] API handler tests cover set, reset, unauthenticated, malformed body, invalid suffix, and repeat sign-in preservation.
- [ ] Generated API types and database code are refreshed from the contract and queries.
