# 01: Web BBCode list rendering and Go word-count vector

Status: resolved

## Goal

Render `[list]` / `[list=1]` with `[*]` items in Community posts, as blocks between paragraphs. Malformed list markup renders as plain text. Lock the word-count rule with a Go test vector.

## Tasks

- Update `renderBbcode` in `apps/web/src/lib/bbcode.ts`:
  - Render `[list]...[/list]` as `<ul>` and `[list=1]...[/list]` as `<ol>`.
  - Each `[*]` starts an `<li>`. An optional `[/*]` is accepted and ignored.
  - Item content runs through the existing formatting (bold, italic, underline, links, images, quotes, video embeds). Newlines inside an item become `<br />`.
  - Render lists at block level: do not wrap a list in `<p>`. Text before and after a list becomes its own `<p>`.
  - A nested `[list]` inside an item renders as plain text; the outer list still renders.
  - Malformed markup renders as plain text: no closing `[/list]`, no `[*]` item, an attribute other than `=1` (e.g. `[list=a]`), or a stray `[*]` outside a list.
- Add a `WordCount` test vector in `apps/api/internal/posts/wordcount_test.go` with list tags: tags do not count, item text does.

## Acceptance

- `[list][*]one[*]two[/list]` renders a `<ul>` with two `<li>` items, not wrapped in `<p>`.
- `[list=1][*]one[*]two[/list]` renders an `<ol>` with two `<li>` items.
- Text before and after a list renders in separate `<p>` elements.
- Formatting, links, images, and video tags work inside an item; a newline in an item renders as `<br />`.
- Nested `[list]` inside an item shows as plain text and the outer list still renders.
- Malformed list markup renders as plain text, and no tag can inject HTML.
- `stripBbcode` output for a list still contains the item text, so excerpts and word count are correct.
- Go word-count test passes; web typecheck and lint pass.

## Comments

- Implemented in `apps/web/src/lib/bbcode.ts` (`parseListItems`, `renderListBlock`, `splitListParts`, `renderParagraphs`).
- Added list word-count vectors in `apps/api/internal/posts/wordcount_test.go`.
- Checked: `go test ./internal/posts/` passed. Web `eslint` passed. `tsc --noEmit` showed only one existing unrelated error in `src/lib/avatar.ts` (missing `animal-avatar-generator` module).
- Checked renderer output with a Node script for: bulleted and numbered lists, paragraphs around lists, bold/link/newline in items, nested list as plain text, optional `[/*]`, malformed markup as plain text, HTML escaping.
- Not checked: browser view of a post with a list (no browser test run).
