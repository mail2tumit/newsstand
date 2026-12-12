// PROTOTYPE Variant B — "Spotlight hero": one featured match (live first,
// else the next kick-off) as a big poster card, then compact two-column
// lists for the rest. Hierarchy: one match matters most.
import Link from "next/link";
import type { Match } from "@/lib/api/client";
import type { MatchZones } from "@/lib/prototype-match-zones";
import { formatKickoffUTC } from "@/lib/matches";

function Crest({ url, size }: { url?: string | null; size: number }) {
  if (!url) return <span style={{ width: size, height: size }} className="inline-block rounded-full bg-slate-200" aria-hidden />;
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={url} alt="" width={size} height={size} className="shrink-0 object-contain" />
  );
}

export function Hero({ match, live }: { match: Match; live: boolean }) {
  const hasScore = match.homeScore != null && match.awayScore != null;
  return (
    <Link href={`/matches/${match.id}`} className="block overflow-hidden rounded-2xl bg-slate-900 p-6 text-white shadow-lg">
      <div className="mb-4 flex items-center justify-between text-xs font-semibold uppercase tracking-widest">
        <span className="text-emerald-300">{match.competition.name}</span>
        {live ? (
          <span className="flex items-center gap-1.5 rounded-full bg-red-600 px-2.5 py-1 text-white">
            <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-white" /> Live
          </span>
        ) : (
          <span className="text-slate-300">{formatKickoffUTC(match.kickoffAt)} UTC</span>
        )}
      </div>
      <div className="flex items-center justify-between gap-4">
        <div className="flex flex-1 flex-col items-center gap-2 text-center">
          <Crest url={match.homeTeam.crestUrl} size={64} />
          <span className="text-base font-bold sm:text-lg">{match.homeTeam.name}</span>
        </div>
        <div className="text-center">
          {hasScore ? (
            <span className="text-4xl font-extrabold tabular-nums sm:text-5xl">{match.homeScore}–{match.awayScore}</span>
          ) : (
            <span className="text-lg font-semibold text-slate-300">vs</span>
          )}
        </div>
        <div className="flex flex-1 flex-col items-center gap-2 text-center">
          <Crest url={match.awayTeam.crestUrl} size={64} />
          <span className="text-base font-bold sm:text-lg">{match.awayTeam.name}</span>
        </div>
      </div>
    </Link>
  );
}

function CompactRow({ match, right }: { match: Match; right: string }) {
  return (
    <li>
      <Link href={`/matches/${match.id}`} className="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-white px-3 py-2.5 text-sm shadow-sm transition-colors hover:border-emerald-300">
        <span className="min-w-0 truncate">
          <span className="font-semibold text-slate-900">{match.homeTeam.name}</span>
          <span className="text-slate-400"> vs </span>
          <span className="font-semibold text-slate-900">{match.awayTeam.name}</span>
        </span>
        <span className={`shrink-0 tabular-nums ${match.status === "live" ? "font-bold text-red-600" : "text-slate-500"}`}>{right}</span>
      </Link>
    </li>
  );
}

export function VariantB({ zones }: { zones: MatchZones }) {
  const { live, upcoming, finished } = zones;
  const hero = live[0] ?? upcoming[0] ?? null;
  const heroIsLive = live.length > 0;
  const restUpcoming = heroIsLive ? upcoming : upcoming.slice(1);
  const restLive = live.slice(1);
  if (!hero && finished.length === 0) {
    return <p className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-600">Nothing on the horizon right now.</p>;
  }
  return (
    <div className="space-y-8">
      {hero && <Hero match={hero} live={heroIsLive} />}
      <div className="grid gap-8 md:grid-cols-2">
        <section className="space-y-3">
          <h3 className="text-sm font-semibold uppercase tracking-wide text-slate-700">Coming up</h3>
          {restLive.length + restUpcoming.length === 0 ? (
            <p className="text-sm text-slate-500">Nothing else scheduled today.</p>
          ) : (
            <ul className="space-y-2">
              {restLive.map((m) => <CompactRow key={m.id} match={m} right={m.homeScore != null ? `${m.homeScore}–${m.awayScore}` : "LIVE"} />)}
              {restUpcoming.map((m) => <CompactRow key={m.id} match={m} right={formatKickoffUTC(m.kickoffAt)} />)}
            </ul>
          )}
        </section>
        <section className="space-y-3">
          <h3 className="text-sm font-semibold uppercase tracking-wide text-slate-700">Just finished</h3>
          {finished.length === 0 ? (
            <p className="text-sm text-slate-500">No results in the last 24 hours.</p>
          ) : (
            <ul className="space-y-2">
              {finished.map((m) => <CompactRow key={m.id} match={m} right={`${m.homeScore ?? "-"}–${m.awayScore ?? "-"}`} />)}
            </ul>
          )}
        </section>
      </div>
    </div>
  );
}
