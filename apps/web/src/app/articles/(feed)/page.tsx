import type { Metadata } from "next";
import Link from "next/link";

import { FeedFilters } from "@/components/feed-filters";
import { FeedList } from "@/components/feed-list";
import { listArticles, listSources } from "@/lib/api/client";
import { LEAGUES, parseOffset, toArray } from "@/lib/articles";

export const metadata: Metadata = {
  title: "Latest football stories",
  description: "The newest football coverage from BBC Sport, ESPN and The Guardian, in one feed.",
};

interface FeedSearchParams {
  league?: string | string[];
  source?: string | string[];
  offset?: string | string[];
}

export default async function ArticlesPage({
  searchParams,
}: {
  searchParams: Promise<FeedSearchParams>;
}) {
  const params = await searchParams;
  const leagues = toArray(params.league);
  const sources = toArray(params.source);
  const offset = parseOffset(params.offset);

  const [page, outlets] = await Promise.all([
    listArticles({ leagues, sources, offset }),
    listSources(),
  ]);

  // A new filter combination is a different feed, so the client list must
  // remount. Without this key its state keeps the stories from the old filters
  // even though the URL and the server-rendered page have changed.
  const feedKey = `${[...leagues].sort().join(",")}|${[...sources].sort().join(",")}`;

  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-6 px-4 py-10 sm:px-6">
      <header className="space-y-2">
        <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
          Newsstand
        </p>
        <h1 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl">
          Football news, one feed
        </h1>
        <p className="max-w-2xl text-slate-600">
          The newest stories from every configured outlet, ordered by when the outlet
          published them. Filter by competition or outlet, then open the original piece.
        </p>
      </header>

      <FeedFilters
        leagues={leagues}
        sources={sources}
        outlets={outlets}
        leagueOptions={LEAGUES}
      />

      <section aria-labelledby="latest-stories-heading" className="space-y-4">
        <h2 id="latest-stories-heading" className="text-sm font-semibold uppercase tracking-wide text-slate-500">
          Latest stories
        </h2>

        {page.articles.length === 0 ? (
          <div className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center">
            <p className="font-medium text-slate-800">No stories match these filters.</p>
            <p className="mt-1 text-sm text-slate-600">
              Try removing a filter, or{" "}
              <Link href="/articles" className="text-emerald-800 underline">
                return to the full feed
              </Link>
              .
            </p>
          </div>
        ) : (
          <FeedList
            key={feedKey}
            initialArticles={page.articles}
            initialNextOffset={page.nextOffset ?? null}
            leagues={leagues}
            sources={sources}
          />
        )}
      </section>
    </main>
  );
}
