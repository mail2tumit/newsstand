// PROTOTYPE Variant A — "Three zones": the grilled design literally.
// Stacked sections (Live / Up next / Just finished) reusing MatchCard.
import { MatchCard } from "@/components/match-card";
import type { MatchZones } from "@/lib/prototype-match-zones";
import { formatKickoffUTC } from "@/lib/matches";

function Section({ title, count, children }: { title: string; count: number; children: React.ReactNode }) {
  return (
    <section className="space-y-3">
      <h3 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-slate-700">
        {title}
        <span className="rounded-full bg-slate-200 px-2 py-0.5 text-xs font-semibold text-slate-600">{count}</span>
      </h3>
      {children}
    </section>
  );
}

export function VariantA({ zones }: { zones: MatchZones }) {
  const { live, upcoming, finished, nextMatch } = zones;
  return (
    <div className="space-y-10">
      {live.length > 0 && (
        <section className="space-y-3">
          <h3 className="flex items-center gap-2 text-base font-bold uppercase tracking-wide text-red-700">
            <span className="relative flex h-2.5 w-2.5">
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-red-500 opacity-60" />
              <span className="relative inline-flex h-2.5 w-2.5 rounded-full bg-red-600" />
            </span>
            Live now
            <span className="rounded-full bg-red-600 px-2 py-0.5 text-xs font-bold text-white">{live.length}</span>
          </h3>
          <div className="rounded-2xl border-2 border-red-300 bg-gradient-to-b from-red-50 to-white p-3 shadow-md">
            <ul className="space-y-3">
              {live.map((m) => (
                <li key={m.id} className="overflow-hidden rounded-xl ring-1 ring-red-200"><MatchCard match={m} /></li>
              ))}
            </ul>
          </div>
        </section>
      )}
      {upcoming.length > 0 ? (
        <Section title="Up next" count={upcoming.length}>
          <ul className="space-y-3">
            {upcoming.map((m) => (
              <li key={m.id}><MatchCard match={m} /></li>
            ))}
          </ul>
        </Section>
      ) : nextMatch ? (
        <Section title="Up next" count={1}>
          <div className="rounded-xl border border-dashed border-emerald-300 bg-emerald-50/50 p-4 text-sm text-slate-700">
            Next match: <strong>{nextMatch.homeTeam.name} vs {nextMatch.awayTeam.name}</strong>{" "}
            — {formatKickoffUTC(nextMatch.kickoffAt)} UTC
          </div>
        </Section>
      ) : null}
      {finished.length > 0 && (
        <Section title="Just finished" count={finished.length}>
          <ul className="space-y-3">
            {finished.map((m) => (
              <li key={m.id}><MatchCard match={m} /></li>
            ))}
          </ul>
        </Section>
      )}
      {live.length === 0 && upcoming.length === 0 && finished.length === 0 && (
        <p className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-600">
          Nothing live, coming up soon, or just finished right now.
        </p>
      )}
    </div>
  );
}
