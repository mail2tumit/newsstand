const LEAGUE_LABELS: Record<string, string> = {
  "premier-league": "Premier League",
  "champions-league": "Champions League",
  "europa-league": "Europa League",
  "la-liga": "La Liga",
  "serie-a": "Serie A",
  bundesliga: "Bundesliga",
  "ligue-1": "Ligue 1",
  "world-cup": "World Cup",
  "fa-cup": "FA Cup",
  general: "General",
};

/** The league labels the API can return, in the order the filter lists them. */
export const LEAGUES = Object.keys(LEAGUE_LABELS);

/** Turns a stored league label into something a reader recognises. */
export function leagueLabel(league: string): string {
  return LEAGUE_LABELS[league] ?? league.replace(/-/g, " ");
}

const dateFormat = new Intl.DateTimeFormat("en-GB", {
  day: "numeric",
  month: "short",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
  timeZone: "UTC",
});

/** Formats an ISO timestamp as the story's original, UTC publication time. */
export function formatPublished(iso: string): string {
  return `${dateFormat.format(new Date(iso))} UTC`;
}

/** Normalises a repeated query parameter into a list of non-empty values. */
export function toArray(value: string | string[] | undefined): string[] {
  if (value === undefined) {
    return [];
  }
  const values = Array.isArray(value) ? value : [value];
  return values.map((item) => item.trim()).filter(Boolean);
}

/** Parses the feed's offset, falling back to the first page on a bad value. */
export function parseOffset(value: string | string[] | undefined): number {
  const raw = Array.isArray(value) ? value[0] : value;
  const offset = Number.parseInt(raw ?? "", 10);
  return Number.isFinite(offset) && offset > 0 ? offset : 0;
}

/**
 * Builds a feed URL from the active filters, adding or removing one value.
 * Repeated values broaden the result, so toggling is add/remove rather than
 * replace.
 */
export function toggleHref({
  leagues,
  sources,
  key,
  value,
}: {
  leagues: string[];
  sources: string[];
  key: "league" | "source";
  value: string;
}): string {
  const active = key === "league" ? leagues : sources;
  const next = active.includes(value)
    ? active.filter((item) => item !== value)
    : [...active, value];

  return feedHref({
    leagues: key === "league" ? next : leagues,
    sources: key === "source" ? next : sources,
  });
}

/** Builds a feed URL from filters, dropping an offset so filtering starts over. */
export function feedHref({
  leagues,
  sources,
}: {
  leagues: string[];
  sources: string[];
}): string {
  const params = new URLSearchParams();
  for (const league of leagues) {
    params.append("league", league);
  }
  for (const source of sources) {
    params.append("source", source);
  }

  const query = params.toString();
  return query ? `/articles?${query}` : "/articles";
}
