import Link from "next/link";

export default function StoryNotFound() {
  return (
    <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-4 px-6 py-12">
      <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
        Story not found
      </p>
      <h1 className="text-3xl font-bold tracking-tight text-slate-900">
        This story is not in the feed.
      </h1>
      <p className="text-slate-600">
        The link may be mistyped or the story may no longer be stored. The rest of the
        feed is still here.
      </p>
      <Link
        href="/articles"
        className="w-fit rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-900"
      >
        Back to the feed
      </Link>
    </main>
  );
}
