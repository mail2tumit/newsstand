"use client";

import { useState } from "react";

import { MatchCard } from "@/components/match-card";
import type { Match, MatchPage } from "@/lib/api/client";
import { MATCH_PAGE_SIZE } from "@/lib/api/client";
import { groupMatches } from "@/lib/matches";

interface MatchListProps {
  initialMatches: Match[];
  initialNextOffset: number | null;
  /** The active competition code, kept on every page request. */
  competition?: string;
  /** The window the first page used, reused so later pages cover the same span. */
  from: string;
  to: string;
}

/**
 * Renders the server-fetched first page and appends later pages in place, so
 * loading more keeps the active competition filter and window.
 */
export function MatchList({
  initialMatches,
  initialNextOffset,
  competition,
  from,
  to,
}: MatchListProps) {
  const [matches, setMatches] = useState(initialMatches);
  const [nextOffset, setNextOffset] = useState(initialNextOffset);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function loadMore() {
    if (nextOffset === null || loading) {
      return;
    }

    setLoading(true);
    setError(null);

    const params = new URLSearchParams({ from, to });
    if (competition) {
      params.set("competition", competition);
    }
    params.set("limit", String(MATCH_PAGE_SIZE));
    params.set("offset", String(nextOffset));

    try {
      const response = await fetch(`/api/v1/matches?${params.toString()}`);
      if (!response.ok) {
        throw new Error(`request failed with status ${response.status}`);
      }

      const page = (await response.json()) as MatchPage;
      setMatches((current) => {
        // Offset paging can repeat a match when the worker inserts between page
        // loads, so drop anything already on screen before appending.
        const seen = new Set(current.map((match) => match.id));
        return [...current, ...page.matches.filter((match) => !seen.has(match.id))];
      });
      setNextOffset(page.nextOffset ?? null);
    } catch {
      setError("Could not load more matches. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  // Zones regroup on every render, so pages appended by "load more" land
  // in their zone instead of trailing a flat chronological list.
  const zones = groupMatches(matches, new Date());

  return (
    <div className="space-y-10">
      {zones.live.length > 0 && (
        <section className="space-y-3" aria-label="Live matches">
          <h3 className="flex items-center gap-2 text-base font-bold uppercase tracking-wide text-red-700">
            <span className="relative flex h-2.5 w-2.5" aria-hidden>
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-red-500 opacity-60" />
              <span className="relative inline-flex h-2.5 w-2.5 rounded-full bg-red-600" />
            </span>
            Live now
            <span className="rounded-full bg-red-600 px-2 py-0.5 text-xs font-bold text-white">
              {zones.live.length}
            </span>
          </h3>
          <div className="rounded-2xl border-2 border-red-300 bg-gradient-to-b from-red-50 to-white p-3 shadow-md">
            <ul className="space-y-3">
              {zones.live.map((match) => (
                <li key={match.id} className="overflow-hidden rounded-xl ring-1 ring-red-200">
                  <MatchCard match={match} />
                </li>
              ))}
            </ul>
          </div>
        </section>
      )}

      {zones.upcoming.length > 0 && (
        <ZoneSection title="Up next" matches={zones.upcoming} />
      )}

      {zones.finished.length > 0 && (
        <ZoneSection title="Just finished" matches={zones.finished} />
      )}

      {zones.other.length > 0 && (
        <ZoneSection title="Postponed or awaiting update" matches={zones.other} muted />
      )}

      {zones.live.length === 0 &&
        zones.upcoming.length === 0 &&
        zones.finished.length === 0 &&
        zones.other.length === 0 && (
          <p className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-600">
            No live, upcoming or just-finished matches in the loaded fixtures.
          </p>
        )}

      {error ? (
        <p role="alert" className="rounded-lg bg-red-50 p-3 text-sm text-red-800">
          {error}
        </p>
      ) : null}

      {nextOffset !== null ? (
        <div className="flex justify-center">
          <button
            type="button"
            onClick={loadMore}
            disabled={loading}
            className="rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-900 disabled:cursor-not-allowed disabled:opacity-60"
          >
            {loading ? "Loading…" : "Load more matches"}
          </button>
        </div>
      ) : (
        <p className="text-center text-sm text-slate-500">
          You have reached the end of the Match Center window.
        </p>
      )}
    </div>
  );
}

function ZoneSection({
  title,
  matches,
  muted = false,
}: {
  title: string;
  matches: Match[];
  muted?: boolean;
}) {
  return (
    <section className="space-y-3" aria-label={title}>
      <h3 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-slate-500">
        {title}
        <span className="rounded-full bg-slate-200 px-2 py-0.5 text-xs font-semibold text-slate-600">
          {matches.length}
        </span>
      </h3>
      <ul className={`space-y-3 ${muted ? "opacity-75" : ""}`}>
        {matches.map((match) => (
          <li key={match.id}>
            <MatchCard match={match} />
          </li>
        ))}
      </ul>
    </section>
  );
}
