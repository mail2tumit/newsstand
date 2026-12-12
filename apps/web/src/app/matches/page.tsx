import type { Metadata } from "next";
import Link from "next/link";

import { CompetitionFilter } from "@/components/competition-filter";
import { MatchList } from "@/components/match-list";
import { PrototypeSwitcher } from "@/components/prototype/PrototypeSwitcher";
import { VariantA } from "@/components/prototype/VariantA";
import { VariantB } from "@/components/prototype/VariantB";
import { VariantC } from "@/components/prototype/VariantC";
import { VariantD } from "@/components/prototype/VariantD";
import type { Match } from "@/lib/api/client";
import { groupMatches } from "@/lib/prototype-match-zones";
import { listCompetitions, listMatches } from "@/lib/api/client";
import { parseOffset } from "@/lib/articles";
import {
  MATCH_DAYS_AHEAD,
  MATCH_DAYS_BACK,
  currentMatchWindow,
  parseCompetition,
} from "@/lib/matches";

export const revalidate = 60;

interface MatchesSearchParams {
  competition?: string | string[];
  offset?: string | string[];
  variant?: string | string[];
}

interface MatchesPrototypeVariant {
  key: string;
  label: string;
}

// PROTOTYPE (throwaway): zone-layout variants for the Match Center,
// switchable via ?variant= in development builds only.
const PROTOTYPE_VARIANTS: MatchesPrototypeVariant[] = [
  { key: "A", label: "Three zones" },
  { key: "B", label: "Spotlight hero" },
  { key: "C", label: "One timeline" },
  { key: "D", label: "Zones + spotlight" },
];

interface MatchesPageProps {
  searchParams: Promise<MatchesSearchParams>;
}

export async function generateMetadata({
  searchParams,
}: MatchesPageProps): Promise<Metadata> {
  const params = await searchParams;
  const code = parseCompetition(params.competition);

  if (!code) {
    return {
      title: "Match Center",
      description:
        "Recent football results and upcoming fixtures across the competitions Newsstand covers.",
    };
  }

  const competitions = await listCompetitions();
  const name = competitions.find((competition) => competition.code === code)?.name ?? code;

  return {
    title: `${name} fixtures and results`,
    description: `Recent results and upcoming ${name} fixtures in the Newsstand Match Center.`,
    alternates: { canonical: `/matches?competition=${encodeURIComponent(code)}` },
  };
}

export default async function MatchesPage({ searchParams }: MatchesPageProps) {
  const params = await searchParams;
  const competition = parseCompetition(params.competition);
  const variantParam = Array.isArray(params.variant) ? params.variant[0] : params.variant;
  const prototypeVariant =
    process.env.NODE_ENV !== "production" &&
    variantParam &&
    PROTOTYPE_VARIANTS.some((v) => v.key === variantParam)
      ? variantParam
      : null;
  const offset = parseOffset(params.offset);
  const { from, to } = currentMatchWindow();

  const [page, competitions] = await Promise.all([
    listMatches({ competition: competition || undefined, from, to, offset }),
    listCompetitions(),
  ]);

  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-6 px-4 py-10 sm:px-6">
      <header className="space-y-2">
        <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
          Match Center
        </p>
        <h1 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl">
          Fixtures and results
        </h1>
        <p className="max-w-2xl text-slate-600">
          Results from the last {MATCH_DAYS_BACK} days, followed by every fixture in the next{" "}
          {MATCH_DAYS_AHEAD} days, ordered by kick-off. Filter by competition, then open a match
          for its details.
        </p>
      </header>

      <CompetitionFilter competitions={competitions} active={competition} />

      <section aria-labelledby="match-list-heading" className="space-y-4">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2
            id="match-list-heading"
            className="text-sm font-semibold uppercase tracking-wide text-slate-500"
          >
            {competition ? "Filtered matches" : "Recent and upcoming"}
          </h2>
          <p className="text-xs text-slate-500">
            {from} to {to} (UTC)
          </p>
        </div>

        {prototypeVariant ? (
          <PrototypeVariantContent variant={prototypeVariant} matches={page.matches} />
        ) : page.matches.length === 0 ? (
          <div className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center">
            <p className="font-medium text-slate-800">No matches in this window.</p>
            <p className="mt-1 text-sm text-slate-600">
              {competition
                ? "This competition has no fixtures from three days back to fourteen days ahead."
                : "Nothing has been synced for these dates yet."}{" "}
              Try another competition, or{" "}
              <Link href="/matches" className="text-emerald-800 underline">
                show every competition
              </Link>
              .
            </p>
          </div>
        ) : (
          <MatchList
            initialMatches={page.matches}
            initialNextOffset={page.nextOffset ?? null}
            competition={competition || undefined}
            from={from}
            to={to}
          />
        )}
      </section>
    </main>
  );
}

// PROTOTYPE (throwaway): renders one zone-layout variant plus the floating
// switcher. Development builds only; ?variant= is ignored in production.
function PrototypeVariantContent({ variant, matches }: { variant: string; matches: Match[] }) {
  const now = new Date();
  const zones = groupMatches(matches, now);
  return (
    <>
      {variant === "A" && <VariantA zones={zones} />}
      {variant === "B" && <VariantB zones={zones} />}
      {variant === "C" && <VariantC zones={zones} nowIso={now.toISOString()} />}
      {variant === "D" && <VariantD zones={zones} /> }
      <PrototypeSwitcher variants={PROTOTYPE_VARIANTS} current={variant} />
    </>
  );
}
