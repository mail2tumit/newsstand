export default function MatchLoading() {
  return (
    <main
      className="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10 sm:px-6"
      aria-busy="true"
    >
      <div className="h-4 w-40 animate-pulse rounded bg-slate-200" />
      <div className="space-y-6 rounded-xl border border-slate-200 bg-white p-5 shadow-sm sm:p-8">
        <div className="flex items-center justify-between">
          <div className="h-5 w-32 animate-pulse rounded-full bg-slate-200" />
          <div className="h-4 w-20 animate-pulse rounded bg-slate-200" />
        </div>
        <div className="mx-auto h-4 w-40 animate-pulse rounded bg-slate-200" />
        <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-4">
          <div className="mx-auto h-16 w-16 animate-pulse rounded-full bg-slate-200" />
          <div className="h-10 w-20 animate-pulse rounded bg-slate-200" />
          <div className="mx-auto h-16 w-16 animate-pulse rounded-full bg-slate-200" />
        </div>
      </div>
      <span className="sr-only">Loading the match…</span>
    </main>
  );
}
