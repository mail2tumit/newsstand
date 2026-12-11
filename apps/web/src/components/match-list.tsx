"use client";

import { useState } from "react";

import { MatchCard } from "@/components/match-card";
import type { Match, MatchPage } from "@/lib/api/client";
import { MATCH_PAGE_SIZE } from "@/lib/api/client";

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

  return (
    <div className="space-y-6">
      <ul className="space-y-3">
        {matches.map((match) => (
          <li key={match.id}>
            <MatchCard match={match} />
          </li>
        ))}
      </ul>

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
