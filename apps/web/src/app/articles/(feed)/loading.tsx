export default function FeedLoading() {
  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-6 px-4 py-10 sm:px-6" aria-busy="true">
      <div className="space-y-3">
        <div className="h-3 w-24 animate-pulse rounded bg-slate-200" />
        <div className="h-9 w-2/3 animate-pulse rounded bg-slate-200" />
        <div className="h-4 w-full max-w-2xl animate-pulse rounded bg-slate-200" />
      </div>
      <div className="h-28 animate-pulse rounded-xl bg-slate-200" />
      <div className="space-y-4">
        {[0, 1, 2, 3].map((item) => (
          <div key={item} className="h-32 animate-pulse rounded-xl bg-slate-200" />
        ))}
      </div>
      <span className="sr-only">Loading the news feed…</span>
    </main>
  );
}
