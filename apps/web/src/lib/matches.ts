import type { Match, MatchStatus } from "@/lib/api/client";

/** How far back the Match Center looks for results, in days. */
export const MATCH_DAYS_BACK = 3;

/** How far ahead the Match Center looks for fixtures, in days. */
export const MATCH_DAYS_AHEAD = 14;

export interface MatchWindow {
  /** Earliest kick-off date, inclusive, as a UTC date. */
  from: string;
  /** Latest kick-off date, inclusive, as a UTC date. */
  to: string;
}

function utcDate(value: Date): string {
  return value.toISOString().slice(0, 10);
}

/**
 * The window the Match Center always asks for: three days back to fourteen
 * ahead, so page one opens on recent results and runs into upcoming fixtures.
 * The API invents no window of its own.
 */
export function currentMatchWindow(now: Date = new Date()): MatchWindow {
  const from = new Date(now);
  from.setUTCDate(from.getUTCDate() - MATCH_DAYS_BACK);

  const to = new Date(now);
  to.setUTCDate(to.getUTCDate() + MATCH_DAYS_AHEAD);

  return { from: utcDate(from), to: utcDate(to) };
}

/** How long a finished result stays in the Match Center's finished zone. */
const FINISHED_WINDOW_MS = 24 * 60 * 60 * 1000;

export interface MatchZones {
  /** Matches currently being played, earliest kick-off first. */
  live: Match[];
  /**
   * Scheduled matches from now until the end (UTC) of the first match day
   * that still has a fixture, earliest kick-off first. Extending to that
   * day's end (instead of a fixed horizon) keeps the zone populated during
   * league breaks without listing fixtures weeks away.
   */
  upcoming: Match[];
  /** Finished matches kicked off within the last 24 hours, newest first. */
  finished: Match[];
  /**
   * Everything else that must not silently vanish: postponed and cancelled
   * matches, plus scheduled matches whose kick-off has passed but whose
   * status the worker has not updated yet.
   */
  other: Match[];
}

function byKickoffAsc(a: Match, b: Match): number {
  return Date.parse(a.kickoffAt) - Date.parse(b.kickoffAt);
}

function endOfUtcDay(iso: string): number {
  const d = new Date(iso);
  return Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate(), 23, 59, 59, 999);
}

/**
 * Splits the fetched window into the Match Center's presentation zones:
 * what is live and coming up first, what just finished next, and nothing
 * older than a day. The API still returns the broad fetch window; this
 * slicing is presentation only, so loaded pages regroup as they arrive.
 */
export function groupMatches(matches: readonly Match[], now: Date): MatchZones {
  const nowMs = now.getTime();

  const live: Match[] = [];
  const future: Match[] = [];
  const finished: Match[] = [];
  const other: Match[] = [];

  for (const match of matches) {
    const kickoffMs = Date.parse(match.kickoffAt);
    if (match.status === "live") {
      live.push(match);
    } else if (match.status === "scheduled" && kickoffMs >= nowMs) {
      future.push(match);
    } else if (match.status === "finished" && kickoffMs >= nowMs - FINISHED_WINDOW_MS) {
      finished.push(match);
    } else {
      other.push(match);
    }
  }

  future.sort(byKickoffAsc);
  const first = future[0];
  // Fixtures beyond the first upcoming match day are deliberately not
  // placed anywhere: the page stays focused on what is happening now.
  const upcoming = first
    ? future.filter((match) => Date.parse(match.kickoffAt) <= endOfUtcDay(first.kickoffAt))
    : [];

  live.sort(byKickoffAsc);
  finished.sort((a, b) => byKickoffAsc(b, a));
  other.sort(byKickoffAsc);

  return { live, upcoming, finished, other };
}

const STATUS_LABELS: Record<MatchStatus, string> = {
  scheduled: "Scheduled",
  live: "Live",
  finished: "Full time",
  postponed: "Postponed",
  cancelled: "Cancelled",
};

/** Turns a stored match status into something a reader recognises. */
export function statusLabel(status: MatchStatus): string {
  return STATUS_LABELS[status] ?? status;
}

const kickoffFormat = new Intl.DateTimeFormat("en-GB", {
  weekday: "short",
  day: "numeric",
  month: "short",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
  timeZone: "UTC",
});

/** The server-rendered kick-off label: explicit UTC, since the server cannot
 * know the reader's timezone. A client component upgrades it after hydration. */
export function formatKickoffUTC(iso: string): string {
  return `${kickoffFormat.format(new Date(iso))} UTC`;
}

/** Reads the competition filter from the URL, normalised to the provider code. */
export function parseCompetition(value: string | string[] | undefined): string {
  const raw = Array.isArray(value) ? value[0] : value;
  return raw?.trim().toUpperCase() ?? "";
}

/**
 * Builds a Match Center URL from the filter and paging position. Changing the
 * filter drops an offset so a narrowed list starts at its first page.
 */
export function matchesHref({
  competition,
  offset = 0,
}: {
  competition?: string;
  offset?: number;
}): string {
  const params = new URLSearchParams();
  if (competition) {
    params.set("competition", competition);
  }
  if (offset > 0) {
    params.set("offset", String(offset));
  }

  const query = params.toString();
  return query ? `/matches?${query}` : "/matches";
}
