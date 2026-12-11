import type { MatchStatus } from "@/lib/api/client";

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
