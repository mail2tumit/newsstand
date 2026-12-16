import { MOCK_POSTS, PROTOTYPE_NOTE } from "./prototype-data";

/**
 * Variant C — "Compact forum + sticky writing panel".
 * Dense, text-first list on the left; the writing surface lives in a
 * persistent right rail with the word budget front and centre.
 */
export const VARIANT_C_NAME = "Compact forum + writing panel";

export function VariantC() {
  return (
    <main className="mx-auto min-h-screen max-w-5xl px-4 py-10 pb-24 sm:px-6">
      <div className="mb-6 rounded-md border border-dashed border-amber-400 bg-amber-50 px-3 py-2 text-xs text-amber-900">
        {PROTOTYPE_NOTE} — Variant C: {VARIANT_C_NAME}
      </div>

      <header className="mb-6 flex flex-wrap items-baseline justify-between gap-2">
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">Community posts</h1>
        <p className="text-sm text-slate-500">Reader-written, under 3 minutes each</p>
      </header>

      <div className="grid gap-6 lg:grid-cols-[1fr_19rem]">
        <section aria-label="Posts" className="divide-y divide-slate-200 rounded-xl border border-slate-200 bg-white">
          {MOCK_POSTS.map((post) => (
            <article key={post.id} className="flex items-start gap-4 px-4 py-4">
              <div className="min-w-0 flex-1">
                <h2 className="text-base font-semibold leading-snug text-slate-900">
                  {post.title}
                </h2>
                <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
                  <span className="font-medium text-slate-700">{post.authorName}</span>
                  {post.teamShort ? (
                    <span className="rounded-full bg-emerald-50 px-2 py-0.5 font-medium text-emerald-800">
                      {post.teamShort}
                    </span>
                  ) : null}
                  <span aria-hidden="true">·</span>
                  <span>{post.words} words</span>
                  {post.referenceUrl ? (
                    <>
                      <span aria-hidden="true">·</span>
                      <span>has a reference link</span>
                    </>
                  ) : null}
                </div>
              </div>
              <span className="shrink-0 rounded-full border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-600">
                {post.readingMinutes} min
              </span>
            </article>
          ))}
        </section>

        <aside>
          <div className="sticky top-6 space-y-3 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
            <div>
              <h2 className="text-base font-bold text-slate-900">Write a post</h2>
              <p className="mt-1 text-xs leading-relaxed text-slate-500">
                Title plus plain text. No markdown. Optional reference link and cover image.
              </p>
            </div>
            <input
              type="text"
              placeholder="Title"
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
            />
            <textarea
              rows={8}
              placeholder="Write your post…"
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
            />
            <div aria-hidden="true" className="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
              <div className="h-full w-0 rounded-full bg-emerald-700" />
            </div>
            <p className="text-xs text-slate-500">
              0 words used · 600 left · about 1 min to read
            </p>
            <details className="text-xs text-slate-600">
              <summary className="cursor-pointer font-medium text-slate-700">
                Reference link and cover image
              </summary>
              <div className="mt-2 space-y-2">
                <input
                  type="url"
                  placeholder="https://example.com/source"
                  className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
                />
                <input
                  type="url"
                  placeholder="https://example.com/image.jpg"
                  className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
                />
              </div>
            </details>
            <button
              type="button"
              className="w-full rounded-lg bg-emerald-800 px-4 py-2 text-sm font-semibold text-white"
            >
              Publish
            </button>
          </div>
        </aside>
      </div>
    </main>
  );
}
