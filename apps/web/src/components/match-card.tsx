import Link from "next/link";

import { KickoffTime } from "@/components/kickoff-time";
import type { Match, Team } from "@/lib/api/client";
import { formatKickoffUTC, statusLabel } from "@/lib/matches";

function TeamSide({ team, side }: { team: Team; side: "home" | "away" }) {
  const home = side === "home";

  return (
    <div
      className={
        home
          ? "flex min-w-0 flex-col items-end gap-1 text-right"
          : "flex min-w-0 flex-col items-start gap-1 text-left"
      }
    >
      <div className={home ? "flex flex-row-reverse items-center gap-2" : "flex items-center gap-2"}>
        {team.crestUrl ? (
          // Crests come from the provider on arbitrary hosts, so they bypass the
          // Image optimizer; the team name next to each crest carries the meaning.
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={team.crestUrl}
            alt=""
            width={28}
            height={28}
            loading="lazy"
            className="h-7 w-7 shrink-0 object-contain"
          />
        ) : null}
        <span className="truncate text-sm font-semibold text-slate-900">{team.name}</span>
      </div>
      {team.shortName && team.shortName !== team.name ? (
        <span className="truncate text-xs text-slate-500">{team.shortName}</span>
      ) : null}
    </div>
  );
}

/** One fixture in the Match Center: competition, both teams, kick-off, score. */
export function MatchCard({ match }: { match: Match }) {
  const hasScore = match.homeScore != null && match.awayScore != null;
  const live = match.status === "live";

  return (
    <Link
      href={`/matches/${match.id}`}
      className="block rounded-xl border border-slate-200 bg-white p-4 shadow-sm transition-colors hover:border-emerald-300 hover:bg-emerald-50/30"
    >
      <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-500">
        <span className="rounded-full bg-emerald-50 px-2 py-0.5 font-medium text-emerald-800">
          {match.competition.name}
        </span>
        <KickoffTime iso={match.kickoffAt} fallback={formatKickoffUTC(match.kickoffAt)} />
      </div>

      <div className="mt-3 grid grid-cols-[1fr_auto_1fr] items-center gap-3">
        <TeamSide team={match.homeTeam} side="home" />

        <div className="min-w-16 text-center">
          {hasScore ? (
            <p className="text-2xl font-bold tabular-nums leading-none text-slate-900">
              {match.homeScore}
              <span aria-hidden="true"> – </span>
              <span className="sr-only"> to </span>
              {match.awayScore}
            </p>
          ) : (
            <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              {statusLabel(match.status)}
            </p>
          )}
          {hasScore ? (
            <p
              className={
                live
                  ? "mt-1 text-xs font-semibold uppercase tracking-wide text-emerald-700"
                  : "mt-1 text-xs font-medium uppercase tracking-wide text-slate-500"
              }
            >
              {statusLabel(match.status)}
            </p>
          ) : null}
        </div>

        <TeamSide team={match.awayTeam} side="away" />
      </div>
    </Link>
  );
}
