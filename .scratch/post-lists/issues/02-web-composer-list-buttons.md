# 02: Web composer list buttons

Status: resolved

## Goal

Add two toolbar buttons to the post composer so a writer can insert a bulleted list or a numbered list without typing the tags.

## Tasks

- Add two buttons to the toolbar in `apps/web/src/components/community/post-composer.tsx`, placed near the Quote button:
  - "List" inserts `[list][*]item[/list]`.
  - "1." inserts `[list=1][*]item[/list]`.
- Both insert as a block at the cursor using the existing `insertBlock` helper, like the Quote button.

## Acceptance

- The toolbar shows "List" and "1." buttons with clear accessible names.
- Clicking "List" inserts `[list][*]item[/list]` as a block at the cursor; the preview shows a bulleted list.
- Clicking "1." inserts `[list=1][*]item[/list]` as a block at the cursor; the preview shows a numbered list.
- Web typecheck and lint pass.

## Comments

- Added "List" (aria-label "Bulleted list") and "1." (aria-label "Numbered list") buttons in `apps/web/src/components/community/post-composer.tsx`, placed after Quote. Both insert a block with `insertBlock`.
- Checked: web `eslint` passed. `tsc --noEmit` showed only one existing unrelated error in `src/lib/avatar.ts` (missing `animal-avatar-generator` module).
- Not checked: clicking the buttons in a browser (no browser test run).
