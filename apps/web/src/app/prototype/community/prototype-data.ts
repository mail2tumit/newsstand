/**
 * PROTOTYPE DATA — mock posts for the Community page UI prototype.
 * In memory only. Do not import from production code.
 */
export interface MockPost {
  id: number;
  slug: string;
  title: string;
  body: string;
  authorName: string;
  teamName: string | null;
  teamShort: string | null;
  createdAt: string;
  readingMinutes: number;
  referenceUrl: string | null;
  hasImage: boolean;
  imageTone: string;
  words: number;
}

export const MOCK_POSTS: MockPost[] = [
  {
    id: 4,
    slug: "derby-day-from-the-kop",
    title: "Derby day from the Kop: what the TV cameras missed",
    body: "The noise before kick-off was not the loudest part. It was the ten minutes after the equaliser, when the whole stand started the same song at slightly different speeds and somehow landed on the same beat. That is the bit the broadcast cut away from.\n\nFrom where I stood, the back four looked nervous every time the ball went wide. It did not show on the stats, but it showed in how quickly the midfield dropped.",
    authorName: "Mali S.",
    teamName: "Liverpool FC",
    teamShort: "Liverpool",
    createdAt: "2026-12-16T09:15:00Z",
    readingMinutes: 2,
    referenceUrl: "https://example.com/derby-report",
    hasImage: true,
    imageTone: "from-emerald-700 via-emerald-500 to-lime-300",
    words: 340,
  },
  {
    id: 3,
    slug: "why-the-false-nine-worked-again",
    title: "Why the false nine worked again, and why it will not next week",
    body: "The space between the lines was there all night because the opposing pivot kept stepping out of it. Next week the pivot will stay home and the same pass will go nowhere. This is not a system that survives being watched twice.\n\nStill, it was lovely to watch once.",
    authorName: "Tum T.",
    teamName: null,
    teamShort: null,
    createdAt: "2026-12-15T18:40:00Z",
    readingMinutes: 1,
    referenceUrl: "https://example.com/tactics-breakdown",
    hasImage: false,
    imageTone: "from-slate-500 to-slate-300",
    words: 180,
  },
  {
    id: 2,
    slug: "translating-a-series-on-away-days",
    title: "I translated a Spanish piece on away days — here are the bits that do not work in English",
    body: "Three things got lost in translation: the word for the travelling support, the joke about the coach driver, and the bit where the writer describes the away end as a small town that appears for ninety minutes and then disappears.\n\nI kept the third one as close to the original as I could.",
    authorName: "Nok P.",
    teamName: "Leeds United FC",
    teamShort: "Leeds United",
    createdAt: "2026-12-14T11:05:00Z",
    readingMinutes: 2,
    referenceUrl: "https://example.com/spanish-original",
    hasImage: true,
    imageTone: "from-sky-700 via-sky-500 to-cyan-200",
    words: 310,
  },
  {
    id: 1,
    slug: "five-a-side-goalkeeping-lessons",
    title: "Five-a-side goalkeeping lessons I wish I had learned at 20",
    body: "Your job is not saving shots. Your job is making the shooter decide early. Stand big, stay big, and let them overthink the near post.\n\nAlso, bring gloves. Nobody respects the person who does not bring gloves.",
    authorName: "Ada F.",
    teamName: "Leeds United FC",
    teamShort: "Leeds United",
    createdAt: "2026-12-13T08:20:00Z",
    readingMinutes: 1,
    referenceUrl: null,
    hasImage: false,
    imageTone: "from-amber-600 to-amber-200",
    words: 140,
  },
];

export const PROTOTYPE_NOTE =
  "PROTOTYPE — mock data only. Nothing here reaches the API or database.";
