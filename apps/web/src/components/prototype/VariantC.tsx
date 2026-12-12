// PROTOTYPE Variant C — "One timeline": no section headers. A single list
// anchored on NOW: just-finished above the line (newest first), the next
// fixtures below it, relative time labels on a left rail.
import Link from "next/link";
import type { Match } from "@/lib/api/client";
import type { MatchZones } from "@/lib/prototype-match-zones";
import { formatKickoffUTC } from "@/lib/matches";

function relativeLabel(iso: string, now: Date): string {
  const t = new Date(iso);
  const startOf = (d: Date) => Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate());
  const dayDiff = Math.round((startOf(t) - startOf(now)) / 86400000);
  const time = t.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit", hour12: false, timeZone: "UTC" });
  const diffH = Math.round((Date.parse(iso) - now.getTime()) / 3600000);
  if (diffH < 0 && Math.abs(diffH) < 24) return `${Math.abs(diffH)}h ago`;
  if (dayDiff === 0) return `Today ${time}`;
  if (dayDiff === 1) return `Tomorrow ${time}`;
  if (dayDiff === -1) return `Yesterday ${time}`;
  return formatKickoffUTC(iso);
}

function Row({ match, now,NowMarker }: { match: Match; now: Date; NowMarker?: boolean }) {
  const live = match.status === "live";
  const score = match.homeScore != null && match.awayScore != null ? `${match.homeScore}–${match.awayScore}` : null;
  return (
    <>
      {NowMarker && (
        <li className="flex items-center gap-3 py-1" aria-hidden>
          <span className="h-px flex-1 bg-red-300" />
          <span className="rounded-full bg-red-600 px-2.5 py-0.5 text-[11px] font-bold uppercase tracking-wider text-white">Now</span>
          <span className="h-px flex-1 bg-red-300" />
        </li>
      )}
      <li>
        <Link href={`/matches/${match.id}`} className="flex items-center gap-4 rounded-lg border border-slate-200 bg-white px-4 py-3 shadow-sm transition-colors hover:border-emerald-300">
          <span className="w-28 shrink-0 text-xs font-semibold text-slate-500">{relativeLabel(match.kickoffAt, now)}</span>
          <span className="min-w-0 flex-1 truncate text-sm">
            <span className="font-semibold text-slate-900">{match.homeTeam.name}</span>
            <span className="text-slate-400"> vs </span>
            <span className="font-semibold text-slate-900">{match.awayTeam.name}</span>
            <span className="ml-2 text-xs text-slate-400">{match.competition.name}</span>
          </span>
          {live ? (
            <span className="flex shrink-0 items-center gap-1.5 text-sm font-bold text-red-600">
              <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-red-600" />{score ?? "LIVE"}
            </span>
          ) : score ? (
            <span className="shrink-0 text-sm font-bold tabular-nums text-slate-800">{score} FT</span>
          ) : (
            <span className="shrink-0 text-xs text-slate-400">Scheduled</span>
          )}
        </Link>
      </li>
    </>
  );
}

export function VariantC({ zones, nowIso }: { zones: MatchZones; nowIso: string }) {
  const now = new Date(nowIso);
  const { live, upcoming, finished, nextMatch } = zones;
  const belowNow = [...live, ...upcoming];
  return (
    <div className="space-y-2">
      <ul className="space-y-2">
        {finished.map((m) => <Row key={m.id} match={m} now={now} />)}
        {belowNow[0] && <Row key={belowNow[0].id} match={belowNow[0]} now={now} NowMarker />}
        {belowNow.slice(1).map((m) => <Row key={m.id} match={m} now={now} />)}
      </ul>
      {belowNow.length === 0 && nextMatch && (
        <p className="pt-2 text-center text-sm text-slate-500">
          Next up: {nextMatch.homeTeam.name} vs {nextMatch.awayTeam.name} — {relativeLabel(nextMatch.kickoffAt, now)} UTC
        </p>
      )}
      {finished.length === 0 && belowNow.length === 0 && !nextMatch && (
        <p className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-600">
          Quiet at the moment — nothing finished recently and nothing coming up.
        </p>
      )}
    </div>
  );
}
