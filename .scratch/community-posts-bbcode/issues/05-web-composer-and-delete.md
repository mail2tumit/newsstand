# 05: Web composer and post delete control

**What to build:** The writing surface for Community posts and the author delete control. A signed-in reader writes a post in the split editor, publishes it, lands on the new post page, and can delete their own post.

- **`/community/new`** — composer using the Variant B editor from prototype `/prototype/community-editor`: BBCode source textarea + toolbar on the left, live rendered preview on the right; Source / Preview tabs on small screens.
  - Toolbar: bold, italic, underline, link, image, quote, YouTube, TikTok, Reel. Each wraps the selection or inserts a placeholder at the cursor.
  - Live word counter and reading-time estimate using the web copy of the shared word-count rule; warns over 600 words and disables publish when over.
  - Optional reference link and cover image URL fields.
  - Submit sends `POST /api/v1/posts` with the Turnstile token; the publish button disables while the request is in flight. On success, navigate to `/community/[slug]`.
  - Server validation errors show clear messages; a rejected short video link tells the user to paste the full video URL.
  - Signed-out state shows a sign-in prompt instead of the form.
- **Delete control** on `/community/[slug]` for the author: confirm, then `DELETE /api/v1/posts/{id}`, then navigate back to `/community`. Cancel does nothing.
- Posts API client gains create and delete functions from the generated schema.

**Blocked by:** 03 (create and delete post API), 04 (web shared BBCode parser and Community pages).

**Status:** resolved

- [x] `/community/new` renders the Variant B split editor with the toolbar, and the preview updates from the shared BBCode module as the user types.
- [x] Toolbar buttons wrap the current selection or insert a placeholder, and the caret lands inside the inserted tag.
- [x] The word counter and reading-time estimate follow the shared rule (Thai text counts); over 600 words shows a warning and blocks publish.
- [x] Signed-out visitors see a sign-in prompt and cannot submit.
- [x] Publish sends the post with the Turnstile token, disables the button while in flight, and on success navigates to the new post page.
- [x] Validation errors from the API are shown; a short-link rejection tells the user to paste the full video URL.
- [x] The author sees a delete control on the post page; confirmed delete removes the post and returns to `/community`, cancel leaves it untouched; non-authors do not see the control.
- [x] Web typecheck and lint pass. No new test framework added.

## Comments

Resolved on `freebuff/community-posts-bbcode`. Added `/community/new` with the Variant B split editor, toolbar, live Thai-aware counter, 600-word block, Turnstile-gated create, and the author-only delete control with inline confirmation on the post page. Typecheck and lint pass.

Rebased onto main after PR #12 removed Turnstile. The composer no longer renders the widget or sends a token.
