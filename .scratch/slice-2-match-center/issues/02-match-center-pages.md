# 02: Match Center pages and navigation

**What to build:** The reader-facing `/matches` and `/matches/[id]` pages, reading the endpoints from issue 01, plus the shared navigation between the feed and the Match Center.

`/matches` lists recent results and upcoming fixtures ordered by kick-off, each showing the competition, both teams, the kick-off time, and the score once the match is finished. It always requests the window from three days ago to fourteen days ahead, so page one opens on recent results and runs into upcoming fixtures. A competition filter (a provider code such as `PL`) narrows the list and is reflected in the URL, so the view is bookmarkable; the active filter is visible and removable. Paging continues past the first page without losing the filter.

`/matches/[id]` shows one match with its competition and both teams, its status, kick-off time, and score, with a clear link back to the Match Center. Both pages are Server Components with the same 60-second revalidation as the feed, generate their own metadata from the match, and provide loading, empty, error, and not-found states. A shared nav lets a reader move between the news feed and the Match Center. Layout reflows to one column on phones, and the list is marked up as a list with meaningful link text.

**Blocked by:** 01 (Competitions, teams, and matches served from Postgres).

**Status:** ready-for-agent

- [ ] `/matches` renders upcoming and recent fixtures from the API, not from mock data.
- [ ] Each row shows competition, both teams, kick-off time, and the score once finished, with no dead space when a score or crest is absent.
- [ ] Kick-off times render a labelled UTC fallback on the server and are reformatted to the reader's timezone by a small client `<time>` component using `Intl`, with no date library.
- [ ] The competition filter is URL state read on the server, is visible, removable, and survives paging.
- [ ] `/matches/[id]` renders the match with competition and team context and links back to the Match Center.
- [ ] Both pages generate metadata (title, description) from the match or competition.
- [ ] Loading, empty, error with retry, and not-found states exist as first-class states.
- [ ] Navigation between the news feed and the Match Center is present and reachable by keyboard and screen reader.
- [ ] Layout is single-column on narrow screens and the list uses list semantics with descriptive link text.
- [ ] Lint, typecheck, and build pass against the generated types.

## Comments
