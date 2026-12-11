import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { CommunitySection } from "@/components/community/community-section";
import { KickoffTime } from "@/components/kickoff-time";
import { getMatch, type Team } from "@/lib/api/client";
import { formatKickoffUTC, statusLabel } from "@/lib/matches";

// Match pages are cached for the same 60-second window as the feed; the worker
// refreshes the rows, and the next reader after expiry sees the new score.
export const revalidate = 60;

interface MatchPageProps {
  params: Promise<{ id: string }>;
}

function parseMatchId(raw: string): number | null {
  const id = Number(raw);
  return Number.isSafeInteger(id) && id > 0 ? id : null;
}

export async function generateMetadata({ params }: MatchPageProps): Promise<Metadata> {
  const { id } = await params;
  const matchId = parseMatchId(id);
  if (matchId === null) {
    notFound();
  }

  const match = await getMatch(matchId);
  if (!match) {
    notFound();
  }

  return {
    title: `${match.homeTeam.name} vs ${match.awayTeam.name}`,
    description: `${match.competition.name} fixture: ${match.homeTeam.name} vs ${match.awayTeam.name}, ${formatKickoffUTC(match.kickoffAt)}.`,
    alternates: { canonical: `/matches/${match.id}` },
  };
}

function TeamBlock({ team }: { team: Team }) {
  return (
    <div className="flex min-w-0 flex-col items-center gap-2 text-center">
      {team.crestUrl ? (
        // Crests come from the provider on arbitrary hosts, so they bypass the
        // Image optimizer; the team name beneath carries the meaning.
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={team.crestUrl}
          alt=""
          width={64}
          height={64}
          className="h-16 w-16 object-contain"
        />
      ) : null}
      <p className="text-base font-semibold text-slate-900">{team.name}</p>
      {team.shortName && team.shortName !== team.name ? (
        <p className="text-xs text-slate-500">{team.shortName}</p>
      ) : null}
      {team.clubColours ? <p className="text-xs text-slate-500">{team.clubColours}</p> : null}
    </div>
  );
}

export default async function MatchDetailPage({ params }: MatchPageProps) {
  const { id } = await params;
  const matchId = parseMatchId(id);
  if (matchId === null) {
    notFound();
  }

  const match = await getMatch(matchId);
  if (!match) {
    notFound();
  }

  const hasScore = match.homeScore != null && match.awayScore != null;

  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10 sm:px-6">
      <Link
        href="/matches"
        className="w-fit text-sm font-medium text-emerald-800 underline-offset-4 hover:underline"
      >
        ← Back to the Match Center
      </Link>

      <article className="space-y-6 rounded-xl border border-slate-200 bg-white p-5 shadow-sm sm:p-8">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="rounded-full bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-800">
            {match.competition.name}
            <span className="ml-1 text-emerald-700/70">{match.competition.code}</span>
          </span>
          <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
            {statusLabel(match.status)}
          </span>
        </div>

        <p className="text-center text-sm text-slate-600">
          <KickoffTime iso={match.kickoffAt} fallback={formatKickoffUTC(match.kickoffAt)} />
        </p>

        <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-4">
          <TeamBlock team={match.homeTeam} />

          <div className="min-w-20 text-center">
            {hasScore ? (
              <p className="text-4xl font-bold tabular-nums leading-none text-slate-900">
                {match.homeScore}
                <span aria-hidden="true"> – </span>
                <span className="sr-only"> to </span>
                {match.awayScore}
              </p>
            ) : (
              <p className="text-sm font-semibold uppercase tracking-wide text-slate-500">
                {match.status === "scheduled" ? "Kick-off" : statusLabel(match.status)}
              </p>
            )}
          </div>

          <TeamBlock team={match.awayTeam} />
        </div>

        <p className="text-center text-xs text-slate-500">
          Home team on the left, away team on the right. Times are stored in UTC and shown in
          your timezone once the page loads.
        </p>
      </article>

      <CommunitySection target={{ kind: "match", id: match.id }} />
    </main>
  );
}
