import Link from "next/link";

export default function PostNotFound() {
  return (
    <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-4 px-6 py-12">
      <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
        Post not found
      </p>
      <h1 className="text-3xl font-bold tracking-tight text-slate-900">
        This post is not here.
      </h1>
      <p className="text-slate-600">
        The link may be mistyped, or the author may have deleted the post. The rest of
        Community is still here.
      </p>
      <Link
        href="/community"
        className="w-fit rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-900"
      >
        Back to Community
      </Link>
    </main>
  );
}
