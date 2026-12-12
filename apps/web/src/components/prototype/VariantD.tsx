// PROTOTYPE Variant D — "Zones + spotlight": Variant A's three zones with
// Variant B's hero pulled out on top for the featured match (live first,
// else the next fixture involving a big club).
import type { Match } from "@/lib/api/client";
import { Hero } from "@/components/prototype/VariantB";
import { VariantA } from "@/components/prototype/VariantA";
import type { MatchZones } from "@/lib/prototype-match-zones";

// Prototype shortlist of big clubs (by name fragment). The real feature
// needs a defensible definition; this is only to judge the layout.
const BIG_TEAMS = [
  "arsenal", "liverpool", "manchester united", "manchester city", "chelsea",
  "tottenham", "newcastle", "real madrid", "barcelona", "bayern", "psg",
  "paris saint-germain", "inter", "milan", "juventus", "dortmund", "leverkusen",
  "napoli", "atlético", "atletico", "porto", "benfica", "ajax", "celtic",
];

function isBig(match: Match): boolean {
  const names = `${match.homeTeam.name} ${match.awayTeam.name}`.toLowerCase();
  return BIG_TEAMS.some((big) => names.includes(big));
}

function pickFeatured(zones: MatchZones): { match: Match; live: boolean } | null {
  if (zones.live.length > 0) return { match: zones.live.find(isBig) ?? zones.live[0]!, live: true };
  const bigUpcoming = zones.upcoming.find(isBig);
  if (bigUpcoming) return { match: bigUpcoming, live: false };
  return zones.nextMatch ? { match: zones.nextMatch, live: false } : null;
}

export function VariantD({ zones }: { zones: MatchZones }) {
  const featured = pickFeatured(zones);
  if (!featured) return <VariantA zones={zones} />;
  const rest: MatchZones = {
    live: zones.live.filter((m) => m.id !== featured.match.id),
    upcoming: zones.upcoming.filter((m) => m.id !== featured.match.id),
    finished: zones.finished,
    nextMatch: zones.nextMatch,
  };
  return (
    <div className="space-y-10">
      <Hero match={featured.match} live={featured.live} />
      <VariantA zones={rest} />
    </div>
  );
}
