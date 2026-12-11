import Link from "next/link";

import type { Competition } from "@/lib/api/client";
import { matchesHref } from "@/lib/matches";

interface CompetitionFilterProps {
  competitions: Competition[];
  /** The active competition code read from the URL, or an empty string. */
  active: string;
}

/**
 * Competition filter and active-filter chip. Everything is a link, so the
 * Match Center is server-rendered from the URL and every view is shareable.
 */
export function CompetitionFilter({ competitions, active }: CompetitionFilterProps) {
  if (competitions.length === 0) {
    return null;
  }

  const activeName = competitions.find((item) => item.code === active)?.name ?? active;

  return (
    <div className="space-y-3">
      {active ? (
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
            Filters
          </span>
          <Link
            href={matchesHref({})}
            aria-label={`Remove ${activeName} filter`}
            className="inline-flex items-center gap-1 rounded-full bg-emerald-800 px-3 py-1 text-xs font-medium text-white hover:bg-emerald-900"
          >
            {activeName}
            <span aria-hidden="true">×</span>
          </Link>
          <Link href={matchesHref({})} className="text-xs font-medium text-emerald-800 underline">
            Clear all
          </Link>
        </div>
      ) : null}

      <nav
        aria-label="Filter by competition"
        className="flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 bg-white p-4 shadow-sm"
      >
        <h2 className="mr-1 text-xs font-semibold uppercase tracking-wide text-slate-500">
          Competition
        </h2>
        <Link
          href={matchesHref({})}
          aria-current={active ? undefined : "page"}
          className={
            active
              ? "inline-block rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-200"
              : "inline-block rounded-full bg-emerald-800 px-3 py-1 text-xs font-medium text-white"
          }
        >
          All
        </Link>
        {competitions.map((competition) => {
          const isActive = competition.code === active;
          return (
            <Link
              key={competition.id}
              href={isActive ? matchesHref({}) : matchesHref({ competition: competition.code })}
              aria-current={isActive ? "page" : undefined}
              className={
                isActive
                  ? "inline-block rounded-full bg-emerald-800 px-3 py-1 text-xs font-medium text-white"
                  : "inline-block rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-200"
              }
            >
              {competition.name}
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
