"use client";

export default function MatchesError({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-4 px-6 py-12">
      <p className="text-xs font-semibold uppercase tracking-widest text-red-700">
        Match Center unavailable
      </p>
      <h1 className="text-3xl font-bold tracking-tight text-slate-900">
        We could not load the fixtures.
      </h1>
      <p className="text-slate-600">
        The match service may be briefly unavailable. Your competition filter is still in the
        URL, so retrying returns to the same view.
      </p>
      <button
        type="button"
        onClick={reset}
        className="w-fit rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-900"
      >
        Try again
      </button>
    </main>
  );
}
