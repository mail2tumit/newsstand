import { MOCK_POSTS, PROTOTYPE_NOTE } from "./prototype-data";

/**
 * Variant A — "Feed + inline composer".
 * Same rhythm as the News feed: one column, composer card at the top,
 * horizontal post cards with thumbnails underneath.
 */
export const VARIANT_A_NAME = "Feed + inline composer";

export function VariantA() {
  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-6 px-4 py-10 pb-24 sm:px-6">
      <div className="rounded-md border border-dashed border-amber-400 bg-amber-50 px-3 py-2 text-xs text-amber-900">
        {PROTOTYPE_NOTE} — Variant A: {VARIANT_A_NAME}
      </div>

      <header className="space-y-2">
        <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
          Newsstand
        </p>
        <h1 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl">
          Community posts
        </h1>
        <p className="max-w-2xl text-slate-600">
          Original writing from readers, under three minutes read. Sign in to publish your own.
        </p>
      </header>

      <section aria-label="Write a post" className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <h2 className="text-lg font-bold tracking-tight text-slate-900">Write a post</h2>
        <div className="mt-3 space-y-3">
          <input
            type="text"
            placeholder="Title"
            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
          />
          <textarea
            rows={4}
            placeholder="Share your own take. Leave a blank line between paragraphs."
            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
          />
          <details className="text-sm text-slate-600">
            <summary className="cursor-pointer font-medium text-slate-700">
              Add a reference link or cover image (optional)
            </summary>
            <div className="mt-2 grid gap-2 sm:grid-cols-2">
              <input
                type="url"
                placeholder="Reference link https://…"
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
              />
              <input
                type="url"
                placeholder="Cover image URL https://…"
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
              />
            </div>
          </details>
          <div className="flex items-center justify-between gap-3">
            <span className="text-xs text-slate-500">0 / 600 words · about 1 min read</span>
            <button
              type="button"
              className="rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white"
            >
              Publish post
            </button>
          </div>
        </div>
      </section>

      <section aria-labelledby="posts-heading-a" className="space-y-4">
        <h2 id="posts-heading-a" className="text-sm font-semibold uppercase tracking-wide text-slate-500">
          Latest posts
        </h2>
        <div className="space-y-4">
          {MOCK_POSTS.map((post) => (
            <article
              key={post.id}
              className="flex flex-col gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row"
            >
              {post.hasImage ? (
                <div
                  aria-hidden="true"
                  className={`h-40 w-full shrink-0 rounded-lg bg-gradient-to-br sm:h-24 sm:w-32 ${post.imageTone}`}
                />
              ) : null}
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
                  <span className="font-medium text-slate-700">{post.authorName}</span>
                  {post.teamShort ? (
                    <span className="rounded-full bg-emerald-50 px-2 py-0.5 font-medium text-emerald-800">
                      {post.teamShort}
                    </span>
                  ) : null}
                  <span aria-hidden="true">·</span>
                  <span>{post.readingMinutes} min read</span>
                </div>
                <h3 className="mt-2 text-lg font-semibold leading-snug text-slate-900">
                  {post.title}
                </h3>
                <p className="mt-1 line-clamp-2 text-sm leading-relaxed text-slate-600">
                  {post.body}
                </p>
              </div>
            </article>
          ))}
        </div>
      </section>
    </main>
  );
}
