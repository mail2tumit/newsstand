import { MOCK_POSTS, PROTOTYPE_NOTE } from "./prototype-data";

/**
 * Variant B — "Featured + side composer".
 * Magazine feel: one hero post with a large cover, post grid below,
 * and writing moved to a top action that opens a side panel.
 */
export const VARIANT_B_NAME = "Featured + side composer";

export function VariantB() {
  const [featured, ...rest] = MOCK_POSTS;
  return (
    <main className="mx-auto flex min-h-screen max-w-5xl flex-col gap-8 px-4 py-10 pb-24 sm:px-6">
      <div className="rounded-md border border-dashed border-amber-400 bg-amber-50 px-3 py-2 text-xs text-amber-900">
        {PROTOTYPE_NOTE} — Variant B: {VARIANT_B_NAME}
      </div>

      <header className="flex flex-wrap items-end justify-between gap-4 border-b border-slate-200 pb-6">
        <div className="space-y-1">
          <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
            Community
          </p>
          <h1 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl">
            Writing from the stands
          </h1>
        </div>
        <button
          type="button"
          className="rounded-full bg-emerald-800 px-5 py-2.5 text-sm font-semibold text-white"
        >
          + Write a post
        </button>
      </header>

      <div className="grid gap-8 lg:grid-cols-[1fr_20rem]">
        <div className="space-y-8">
          {featured ? (
            <article className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
              <div
                aria-hidden="true"
                className={`flex h-56 items-end bg-gradient-to-br p-5 sm:h-72 ${featured.imageTone}`}
              >
                <span className="rounded-full bg-black/40 px-2.5 py-1 text-xs font-medium text-white">
                  Featured post
                </span>
              </div>
              <div className="space-y-3 p-5 sm:p-6">
                <div className="flex flex-wrap items-center gap-2 text-xs text-slate-500">
                  <span className="font-medium text-slate-800">{featured.authorName}</span>
                  {featured.teamShort ? (
                    <span className="rounded-full bg-emerald-50 px-2 py-0.5 font-medium text-emerald-800">
                      {featured.teamShort}
                    </span>
                  ) : null}
                  <span aria-hidden="true">·</span>
                  <span>{featured.readingMinutes} min read</span>
                  {featured.referenceUrl ? (
                    <>
                      <span aria-hidden="true">·</span>
                      <span>references a source</span>
                    </>
                  ) : null}
                </div>
                <h2 className="text-2xl font-bold leading-tight tracking-tight text-slate-900">
                  {featured.title}
                </h2>
                <p className="line-clamp-3 text-sm leading-relaxed text-slate-600">
                  {featured.body}
                </p>
                <a href="#" className="inline-block text-sm font-semibold text-emerald-800 underline-offset-4 hover:underline">
                  Read the full post →
                </a>
              </div>
            </article>
          ) : null}

          <div className="grid gap-5 sm:grid-cols-2">
            {rest.map((post) => (
              <article
                key={post.id}
                className="flex flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm"
              >
                {post.hasImage ? (
                  <div
                    aria-hidden="true"
                    className={`h-32 w-full bg-gradient-to-br ${post.imageTone}`}
                  />
                ) : (
                  <div aria-hidden="true" className="h-2 w-full bg-slate-200" />
                )}
                <div className="flex flex-1 flex-col gap-2 p-4">
                  <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
                    <span className="font-medium text-slate-700">{post.authorName}</span>
                    <span aria-hidden="true">·</span>
                    <span>{post.readingMinutes} min read</span>
                  </div>
                  <h3 className="text-base font-semibold leading-snug text-slate-900">
                    {post.title}
                  </h3>
                  <p className="line-clamp-3 text-sm leading-relaxed text-slate-600">
                    {post.body}
                  </p>
                  <span className="mt-auto pt-1 text-sm font-semibold text-emerald-800">
                    Read more →
                  </span>
                </div>
              </article>
            ))}
          </div>
        </div>

        <aside className="hidden lg:block">
          <div className="sticky top-6 space-y-3 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
            <h2 className="text-base font-bold text-slate-900">Write a post</h2>
            <p className="text-xs leading-relaxed text-slate-500">
              Under three minutes read. Plain text, blank line between paragraphs.
            </p>
            <input
              type="text"
              placeholder="Title"
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
            />
            <textarea
              rows={7}
              placeholder="Your post…"
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
            />
            <input
              type="url"
              placeholder="Reference link (optional)"
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
            />
            <input
              type="url"
              placeholder="Cover image URL (optional)"
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm placeholder:text-slate-400"
            />
            <div className="flex items-center justify-between text-xs text-slate-500">
              <span>0 / 600 words</span>
              <span>about 1 min</span>
            </div>
            <button
              type="button"
              className="w-full rounded-full bg-emerald-800 px-4 py-2 text-sm font-semibold text-white"
            >
              Publish post
            </button>
          </div>
        </aside>
      </div>
    </main>
  );
}
