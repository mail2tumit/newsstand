import Link from "next/link";

import type { Source } from "@/lib/api/client";
import { leagueLabel, toggleHref } from "@/lib/articles";

interface FeedFiltersProps {
  leagues: string[];
  sources: string[];
  outlets: Source[];
  leagueOptions: string[];
}

/**
 * Filter controls and active-filter chips. Everything is a link, so the feed is
 * server-rendered from the URL and every filtered view is shareable.
 */
export function FeedFilters({
  leagues,
  sources,
  outlets,
  leagueOptions,
}: FeedFiltersProps) {
  const hasFilters = leagues.length > 0 || sources.length > 0;

  return (
    <div className="space-y-4">
      {hasFilters ? (
        <div className="flex flex-wrap items-center gap-2" aria-label="Active filters">
          <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
            Filters
          </span>
          {leagues.map((league) => (
            <Link
              key={`league-${league}`}
              href={toggleHref({ leagues, sources, key: "league", value: league })}
              className="inline-flex items-center gap-1 rounded-full bg-emerald-800 px-3 py-1 text-xs font-medium text-white hover:bg-emerald-900"
              aria-label={`Remove ${leagueLabel(league)} filter`}
            >
              {leagueLabel(league)}
              <span aria-hidden="true">×</span>
            </Link>
          ))}
          {sources.map((source) => (
            <Link
              key={`source-${source}`}
              href={toggleHref({ leagues, sources, key: "source", value: source })}
              className="inline-flex items-center gap-1 rounded-full bg-slate-700 px-3 py-1 text-xs font-medium text-white hover:bg-slate-800"
              aria-label={`Remove ${source} filter`}
            >
              {outlets.find((outlet) => outlet.slug === source)?.name ?? source}
              <span aria-hidden="true">×</span>
            </Link>
          ))}
          <Link href="/articles" className="text-xs font-medium text-emerald-800 underline">
            Clear all
          </Link>
        </div>
      ) : null}

      <nav
        aria-label="Filter the feed"
        className="grid gap-5 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:grid-cols-2"
      >
        <section>
          <h2 className="text-xs font-semibold uppercase tracking-wide text-slate-500">League</h2>
          <ul className="mt-2 flex flex-wrap gap-2">
            {leagueOptions.map((league) => {
              const active = leagues.includes(league);
              return (
                <li key={league}>
                  <Link
                    href={toggleHref({ leagues, sources, key: "league", value: league })}
                    aria-current={active ? "true" : undefined}
                    className={
                      active
                        ? "inline-block rounded-full bg-emerald-800 px-3 py-1 text-xs font-medium text-white"
                        : "inline-block rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-200"
                    }
                  >
                    {leagueLabel(league)}
                  </Link>
                </li>
              );
            })}
          </ul>
        </section>

        <section>
          <h2 className="text-xs font-semibold uppercase tracking-wide text-slate-500">Outlet</h2>
          {outlets.length > 0 ? (
            <ul className="mt-2 flex flex-wrap gap-2">
              {outlets.map((outlet) => {
                const active = sources.includes(outlet.slug);
                return (
                  <li key={outlet.slug}>
                    <Link
                      href={toggleHref({ leagues, sources, key: "source", value: outlet.slug })}
                      aria-current={active ? "true" : undefined}
                      className={
                        active
                          ? "inline-block rounded-full bg-slate-700 px-3 py-1 text-xs font-medium text-white"
                          : "inline-block rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-200"
                      }
                    >
                      {outlet.name}
                    </Link>
                  </li>
                );
              })}
            </ul>
          ) : (
            <p className="mt-2 text-xs text-slate-500">No outlets are configured yet.</p>
          )}
        </section>
      </nav>

      <p className="text-xs text-slate-500">
        Showing {hasFilters ? "the matching stories" : "all stories"}.
        Filters combine, and repeating a value broadens the result.
      </p>
    </div>
  );
}
