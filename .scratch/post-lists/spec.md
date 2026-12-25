# Post lists in Community posts

Status: ready-for-agent

## Problem Statement

Community posts support paragraphs, formatting, links, images, quotes, and video embeds, but no lists. Readers writing match reports, tactical notes, or player ratings cannot show a bulleted or numbered series, so they fall back to plain lines with dashes.

## Solution

Add a list tag to the Community post BBCode subset:

- `[list][*]item one[*]item two[/list]` renders a bulleted list.
- `[list=1][*]item one[*]item two[/list]` renders a numbered list (1, 2, 3).
- `[*]` starts each item. A trailing `[/*]` is optional and accepted.
- A list item may contain the same tags as the rest of the body: `[b]`, `[i]`, `[u]`, `[url]`, `[img]`, `[quote]`, and the video tags. A newline inside an item renders as a line break.
- Lists do not nest: a `[list]` inside an item renders as plain text, and the outer list still renders.
- Malformed list markup (no closing `[/list]`, no `[*]` item, an unknown attribute such as `[list=a]`, or a stray `[*]` outside a list) renders as plain text. The API does not reject the post for it.
- A list is a block: it sits between paragraphs and never inside a `<p>`.
- Applies to Community posts only; Comments do not support lists.
- The composer toolbar gets two buttons: "List" inserts `[list][*]item[/list]`, and "1." inserts `[list=1][*]item[/list]`.

## User Stories

1. As a signed-in User, I want a bulleted list, so that I can show a set of points in a post.
2. As a signed-in User, I want a numbered list, so that I can show ranked points or steps.
3. As a signed-in User, I want to put bold text, links, images, or a video inside a list item, so that the list is as rich as the rest of the post.
4. As a signed-in User, I want composer buttons for a bulleted and a numbered list, so that I do not have to remember the tags.
5. As a reader, I want a list to render as a real list between paragraphs, so that the post reads cleanly and the HTML is valid.
6. As a reader, I want malformed list markup to show as plain text, so that broken tags never produce odd layout or errors.
7. As a reader, I want nested list tags inside an item to show as plain text, so that the outer list still renders.
8. As a reader, I want list tags not to count toward the 600-word limit, so that formatting does not use up my word budget.
9. As a reader, I want list text to appear in the post excerpt, so that the list page preview shows the writing.
10. As a maintainer, I want the list word-count rule checked by a Go test vector, so that list tags stay excluded from the word count.

## Implementation Decisions

### Modules

- **Web BBCode module `apps/web/src/lib/bbcode.ts`** — add list rendering to `renderBbcode`. The parser is regex-based today; list handling must place `<ul>` / `<ol>` at block level: split the body into blocks so text runs become `<p>` and each list becomes `<ul>` or `<ol>` with `<li>` items. Tags inside items run through the existing formatting passes. Nested `[list]` inside an item stays literal text; the outer list still renders.
- **Composer `apps/web/src/components/community/post-composer.tsx`** — two toolbar buttons inserted as a block at the cursor, using `insertBlock`: "List" (`[list][*]item[/list]`) and "1." (`[list=1][*]item[/list]`).
- **Go `apps/api/internal/posts`** — no rule change. `StripBBCode` already removes any `[ ... ]` span, so list tags do not count as words, and `ValidateBBCode` ignores list tags. Add a word-count test vector with list tags.

### Rendering rules

| Input | Rendered as |
| --- | --- |
| `[list][*]one[*]two[/list]` | `<ul><li>one</li><li>two</li></ul>` |
| `[list=1][*]one[*]two[/list]` | `<ol><li>one</li><li>two</li></ol>` |
| `[*]one[/*]` inside a list | `<li>one</li>` (`[/*]` accepted and ignored) |
| newline inside an item | `<br />` inside the `<li>` |
| nested `[list]` inside an item | plain text |
| unclosed `[list]`, no `[*]`, `[list=a]`, stray `[*]` | plain text |

- All user text is escaped before tags are applied, as today.
- A list splits surrounding paragraphs: text before and after a list becomes its own `<p>`.
- List styling matches the post text (slate text, normal disc/decimal markers, left padding).
- No change to storage, API shape, OpenAPI contract, word limit, or excerpt logic (`stripBbcode` already removes list tags).

## Out of Scope

- Nested lists.
- Lists in Comments.
- Custom list markers (letters, Roman numerals) beyond `[list=1]`.
- Editing a published post.

## Testing Decisions

- **Go:** add a `WordCount` test vector covering list tags (tags do not count; item text does).
- **Web:** the repo has no web test runner. Check by typecheck, lint, and the composer preview / post page rendering manually. The Go word-count test is the only automated check.
- No API, database, or contract changes, so no HTTP tests change.

## Further Notes

- No production code has been written yet. Implementation starts only after explicit confirmation, on a branch `<model-slug>/post-lists` derived from `PI_MODEL`.
- Tickets: `issues/01-web-bbcode-list-rendering.md`, `issues/02-web-composer-list-buttons.md`.
