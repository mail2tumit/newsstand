import Link from "next/link";

export default function MatchNotFound() {
  return (
    <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-4 px-6 py-12">
      <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
        Match not found
      </p>
      <h1 className="text-3xl font-bold tracking-tight text-slate-900">
        This match is not in the Match Center.
      </h1>
      <p className="text-slate-600">
        The link may be mistyped, or the fixture may sit outside the three-day to two-week
        window. The rest of the Match Center is still here.
      </p>
      <Link
        href="/matches"
        className="w-fit rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-900"
      >
        Back to the Match Center
      </Link>
    </main>
  );
}
