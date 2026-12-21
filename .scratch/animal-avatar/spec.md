# Spec: Animal Avatar with hidden seed

Status: ready-for-agent

## Problem Statement

A signed-in User currently has only the avatar from their Google profile. There is no way for a User to choose a different picture, and the display name they choose is the only name they control. The User wants a picture of their own choosing — an Animal Avatar generated from a name they choose — without losing their Google profile picture, and without exposing or managing a random number by hand. They also want the display name to remain the name they chose, independent of the avatar.

The prototype settled the interaction: the User edits their display name, an animal avatar is generated from that name plus a hidden random suffix, the suffix is never shown, a Random action re-rolls the suffix, and a Reset action returns the User to their Google profile picture.

## Solution

Let a signed-in User choose an Animal Avatar while keeping their Google profile picture as the default and the reset target. Persist a hidden random suffix separately from the display name and from the Google picture URL. The web app generates the Animal Avatar on the client by combining the User's chosen display name with that stored suffix, so the result is deterministic and changes when the User changes their display name. Reset clears the stored suffix and restores the Google profile picture. The same avatar is used in the shared navigation, beside Comments, and beside Posts.

## User Stories

1. As a signed-in User, I want my Google profile picture shown by default, so that my existing identity is unchanged until I choose otherwise.
2. As a signed-in User, I want to choose an Animal Avatar, so that I can be represented by a picture I picked.
3. As a signed-in User, I want the Animal Avatar to replace my Google profile picture everywhere my avatar appears, so that my identity is consistent.
4. As a signed-in User, I want a Reset action, so that I can go back to my Google profile picture at any time.
5. As a signed-in User, I want Reset to clear my Animal Avatar rather than delete my Google profile picture, so that I can switch back and forth.
6. As a signed-in User, I want to choose my own display name, so that the name shown beside my Comments and Posts is the one I picked.
7. As a signed-in User, I want my Animal Avatar generated from my chosen display name, so that the picture reflects the name I chose.
8. As a signed-in User, I want to change my display name and see my Animal Avatar change with it, so that my name and picture stay in sync.
9. As a signed-in User, I want my chosen display name preserved when I sign in again with Google, so that signing in does not overwrite it.
10. As a signed-in User, I want the random number used to generate my Animal Avatar kept hidden, so that I do not have to understand or copy it.
11. As a signed-in User, I want a Random action, so that I can get a different Animal Avatar without inventing a value myself.
12. As a signed-in User, I want Random to keep my display name, so that only the picture changes.
13. As a signed-in User, I want the generated avatar to be deterministic, so that the same display name and hidden suffix always produce the same picture.
14. As a signed-in User, I want the Animal Avatar generated on my device, so that no picture file needs to be uploaded or stored.
15. As a signed-in User, I want the avatar setting available where I edit my display name on the Community page, so that I can manage my profile in one place.
16. As a signed-in User reading an Article or match, I want the same avatar setting available beside my display name and favourite Team in the discussion, so that I do not have to leave the discussion to change it.
17. As a signed-in User, I want the avatar in the shared navigation to update after I choose or reset it, so that the header agrees with the rest of the site.
18. As a signed-in User, I want to see my Animal Avatar beside the Comments and Posts I write, so that other readers see the same picture I do.
19. As a reader, I want other Users' Animal Avatars shown beside their Comments and Posts, so that I can recognise them consistently.
20. As a reader whose Google profile has no picture, I want the existing no-avatar behaviour preserved when I have no Animal Avatar, so that nothing new is invented.
21. As a signed-in User, I want the hidden suffix saved when I choose or re-roll an Animal Avatar, so that it survives a reload or a new device.
22. As a signed-in User, I want a failed save to leave my current avatar unchanged, so that a network error does not silently change my profile.
23. As a signed-in User, I want the save state indicated while it is in progress, so that I know whether my change was applied.
24. As a signed-in User, I want the Random action to have a clear label, so that I know it changes the animal picture and not my display name.
25. As a signed-out reader, I want a sign-in prompt instead of the avatar controls, so that I know why I cannot use them.
26. As a signed-in User, I want no uniqueness requirement on the name used for generation, so that two Users may share a display name or an Animal Avatar.
27. As a signed-in User, I want my Google profile picture kept as the reset target even after signing in repeatedly, so that reset always has a source.
28. As a maintainer, I want the avatar rule recorded in the domain glossary, so that the code and the language agree.
29. As a maintainer, I want the hidden suffix treated as an internal value, so that it is not presented as part of the User's public identity.
30. As a maintainer, I want the new setting to use the same authentication and session behaviour as the display-name setting, so that access control stays consistent.

## Implementation Decisions

- The feature is a single new authenticated write on the existing User profile surface: set the hidden avatar suffix to a string, or to null to reset. It returns the updated signed-in User, matching the existing display-name and favourite-Team write pattern.
- The API contract exposes the hidden suffix on the signed-in User and on Comment/Post authors as a nullable internal field. It is deliberately not described to end users and is never rendered as text.
- Persistence adds one nullable text column on the User record for the hidden suffix. Repeat Google sign-in must not overwrite it, just as it must not overwrite a chosen display name.
- Database reads for the signed-in User and for Comment/Post authors include the new suffix. No new read endpoint is added.
- The value persisted and sent over the wire is the hidden suffix component only. The generator seed is composed in the web app from the User's chosen display name and that suffix. This is the decision captured in the prototype:

  ```ts
  type AvatarSource = "google" | "animal";

  function seedFor(displayName: string, hiddenSuffix: string): string {
    return `${displayName.trim() || "avatar"}-${hiddenSuffix}`;
  }
  ```

  (From the chosen prototype: display name is user-chosen; the suffix is stored separately and never shown.)
- The write is an authenticated `PUT /api/v1/me/avatar-seed`. It accepts a non-empty suffix of at most 64 characters after trimming, or null to reset, and returns the updated signed-in User.
- A null suffix means "no Animal Avatar chosen": render the Google profile picture. A non-null suffix means "Animal Avatar chosen": render the generated SVG instead.
- Google sign-in continues to refresh the stored Google picture URL on every login; that URL remains the reset target. The new suffix is not part of the sign-in upsert, so repeat sign-in leaves it untouched.
- Changing the display name leaves the suffix untouched; because the seed is composed at render time, the Animal Avatar changes with the display name.
- Random generates a new suffix in the web app and saves it through the same write. It never generates or displays a free-form seed.
- Reset sends null through the same write. It does not clear the display name, the favourite Team, or the stored Google picture URL.
- The web app uses the existing client-side `animal-avatar-generator` library with fixed options (round, blackout, default palettes). No server-side SVG generation and no image upload/storage are introduced.
- The shared navigation and the discussion island use separate query clients. After a save or reset, the avatar-setting write must refresh the navigation using the same cross-scope approach already used after a display-name save; invalidating only the local query client is insufficient.
- All avatar rendering — shared navigation, Comment author badges, Post author badges — goes through one shared helper that takes the source (Google vs animal), the display name, and the suffix. This keeps the three render sites consistent.
- The chosen Variant A section is mounted where display name is edited: the Community profile card, and the matching profile controls in the Article/match discussion area. Both use the same component and the same write.
- The web API client gains one write function mirroring the existing settings writes, and regenerates contract types from the OpenAPI contract.
- The domain glossary already describes the User's display name as user-chosen and the avatar as Google-by-default with an Animal Avatar override and reset; no further glossary change is needed.

## Testing Decisions

- A good test exercises the external behaviour: an authenticated write changes the persisted suffix, the response reports the new value, a null write clears it, and repeat Google sign-in leaves it intact. Tests should not assert on SQL strings or helper internals.
- Backend tests use the existing HTTP-handler seam with the stub store and fake Google provider already used for display-name and favourite-Team settings. The stub store needs the new suffix field so repeat sign-in can assert it is preserved. Add cases for: set suffix, reset with null, unauthenticated write, malformed body, over-long or empty suffix, and unchanged display name and suffix after repeat sign-in.
- Assert that the signed-in User payload and the Comment/Post author payloads carry the new nullable field, because that is what the web app needs to render avatars for self and others.
- The web app has no unit-test harness; verify through lint, typecheck, and manual inspection of the prototype-validated flow. Do not add a new test framework in this slice.
- Prior art: existing settings handler tests, Google sign-in/callback tests, and comment/post author projection tests. Reuse their style and fixtures rather than inventing a new fixture layer.

## Out of Scope

- Uploading, storing, or serving avatar image files.
- Free-form seed entry, seed history, or a gallery of predefined animals.
- A separate username or handle; display name is the only user-chosen name.
- Uniqueness checks, reserved names, or moderation of display names.
- Server-side SVG generation or exposing the suffix as a public profile attribute.
- Changing how Reactions or favourite Teams work.
- Changing the Google sign-in flow beyond not overwriting the new suffix.
- Adding the avatar section to surfaces other than the Community profile card and the Article/match discussion profile controls.
- Adding a web unit-test framework.

## Further Notes

- The prototype is throwaway and in-memory only; its validated decision is the seed composition and the hidden-suffix UX, not its mock state or styling code.
- The generated SVG is deterministic for a given library version; upgrading `animal-avatar-generator` may change pictures, which is acceptable.
- If a User has no Google picture and no Animal Avatar, the existing "no avatar" rendering remains.
- Implementation must still follow the repo rule: create numbered tickets before any code change.
