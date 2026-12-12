// PROTOTYPE — throwaway code for judging the Match Center zone layout.
// Do not promote as-is; the real implementation rewrites this properly.
//
// Question being answered: "What should the Match Center look like when it
// shows only live matches, the next fixtures, and results finished in the
// last 24 hours — instead of three days back to fourteen ahead?"
import type { Match } from "@/lib/api/client";

export interface MatchZones {
  /** Matches currently being played, earliest kick-off first. */
  live: Match[];
  /** Scheduled matches from now until the end (UTC) of the first match day. */
  upcoming: Match[];
  /** Finished matches kicked off within the last 24 hours, newest first. */
  finished: Match[];
  /** The single next scheduled match overall, when one exists in the data. */
  nextMatch: Match | null;
}

const DAY_MS = 24 * 60 * 60 * 1000;

function byKickoffAsc(a: Match, b: Match): number {
  return Date.parse(a.kickoffAt) - Date.parse(b.kickoffAt);
}

function endOfUtcDay(iso: string): number {
  const d = new Date(iso);
  return Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate(), 23, 59, 59, 999);
}

export function groupMatches(matches: Match[], now: Date): MatchZones {
  const nowMs = now.getTime();

  const live = matches.filter((m) => m.status === "live").sort(byKickoffAsc);

  const future = matches
    .filter((m) => m.status === "scheduled" && Date.parse(m.kickoffAt) >= nowMs)
    .sort(byKickoffAsc);
  const first = future[0] ?? null;
  const dayEnd = first ? endOfUtcDay(first.kickoffAt) : 0;
  const upcoming = future.filter((m) => Date.parse(m.kickoffAt) <= dayEnd);

  const finished = matches
    .filter((m) => m.status === "finished" && Date.parse(m.kickoffAt) >= nowMs - DAY_MS)
    .sort((a, b) => byKickoffAsc(b, a));

  return { live, upcoming, finished, nextMatch: first };
}
