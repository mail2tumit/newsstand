import type { components } from "@/lib/api/schema";

type HealthResponse = components["schemas"]["HealthResponse"];

async function fetchApiHealth(): Promise<
  { ok: true; data: HealthResponse } | { ok: false; error: string }
> {
  const apiBase = process.env.API_INTERNAL_URL || "http://localhost:8080";

  try {
    const res = await fetch(`${apiBase}/api/v1/healthz`, {
      cache: "no-store",
    });
    const data = (await res.json()) as HealthResponse;
    return { ok: true, data };
  } catch {
    return {
      ok: false,
      error: "Go Gin API is not running yet (start with `mise run api`).",
    };
  }
}

export default async function HomePage() {
  const health = await fetchApiHealth();

  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center gap-6 px-6 py-12">
      <header className="space-y-2">
        <span className="inline-block rounded-full bg-emerald-100 px-3 py-1 text-xs font-semibold text-emerald-800">
          Slice 0 · Monorepo Skeleton
        </span>
        <h1 className="text-3xl font-bold tracking-tight text-slate-900">
          Newsstand — Football News &amp; Community
        </h1>
        <p className="text-slate-600">
          Next.js App Router (Server Component) talking to Go Gin + PostgreSQL via an
          OpenAPI contract.
        </p>
      </header>

      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-500">
          Backend Health Check (Server-Side Fetch)
        </h2>

        {health.ok ? (
          <dl className="mt-4 grid grid-cols-2 gap-4 text-sm">
            <div>
              <dt className="text-slate-500">API Status</dt>
              <dd className="mt-1 font-mono font-semibold text-emerald-700">
                {health.data.status}
              </dd>
            </div>
            <div>
              <dt className="text-slate-500">Database</dt>
              <dd className="mt-1 font-mono font-semibold text-emerald-700">
                {health.data.database}
              </dd>
            </div>
            <div>
              <dt className="text-slate-500">Service</dt>
              <dd className="mt-1 font-mono text-slate-800">
                {health.data.service}
              </dd>
            </div>
            <div>
              <dt className="text-slate-500">Timestamp</dt>
              <dd className="mt-1 font-mono text-slate-800">
                {health.data.timestamp}
              </dd>
            </div>
          </dl>
        ) : (
          <p className="mt-3 rounded-lg bg-amber-50 p-3 text-sm text-amber-800">
            {health.error}
          </p>
        )}
      </section>

      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-500">
          Next Learning Milestones
        </h2>
        <ul className="mt-3 list-disc space-y-1.5 pl-5 text-sm text-slate-700">
          <li>Slice 1: News Feed (Next.js mock UI -&gt; Go RSS sync + Postgres)</li>
          <li>Slice 2: Match Center (football-data.org synced to Postgres)</li>
          <li>Slice 3: Google OAuth + 1-level Community Threads &amp; Turnstile</li>
          <li>Slice 4: Vercel + Render/Fly.io + Neon + Cloudflare deploy</li>
        </ul>
      </section>
    </main>
  );
}
