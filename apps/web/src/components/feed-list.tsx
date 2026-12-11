"use client";

import { useState } from "react";

import { ArticleCard } from "@/components/article-card";
import type { Article, ArticlePage } from "@/lib/api/client";
import { FEED_PAGE_SIZE } from "@/lib/api/client";

interface FeedListProps {
  initialArticles: Article[];
  initialNextOffset: number | null;
  leagues: string[];
  sources: string[];
}

/**
 * Renders the server-fetched first page and appends later pages in place, so
 * loading more keeps the active filters and never discards what is on screen.
 */
export function FeedList({
  initialArticles,
  initialNextOffset,
  leagues,
  sources,
}: FeedListProps) {
  const [articles, setArticles] = useState(initialArticles);
  const [nextOffset, setNextOffset] = useState(initialNextOffset);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function loadMore() {
    if (nextOffset === null || loading) {
      return;
    }

    setLoading(true);
    setError(null);

    const params = new URLSearchParams();
    for (const league of leagues) {
      params.append("league", league);
    }
    for (const source of sources) {
      params.append("source", source);
    }
    params.set("limit", String(FEED_PAGE_SIZE));
    params.set("offset", String(nextOffset));

    try {
      const response = await fetch(`/api/v1/articles?${params.toString()}`);
      if (!response.ok) {
        throw new Error(`request failed with status ${response.status}`);
      }

      const page = (await response.json()) as ArticlePage;
      setArticles((current) => {
        // Offset paging can repeat a story when new ones arrive between page
        // loads, so drop anything already on screen before appending.
        const seen = new Set(current.map((article) => article.slug));
        return [...current, ...page.articles.filter((article) => !seen.has(article.slug))];
      });
      setNextOffset(page.nextOffset ?? null);
    } catch {
      setError("Could not load more stories. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-6">
      <ul className="space-y-4">
        {articles.map((article) => (
          <li key={article.slug}>
            <ArticleCard article={article} />
          </li>
        ))}
      </ul>

      {error ? (
        <p role="alert" className="rounded-lg bg-red-50 p-3 text-sm text-red-800">
          {error}
        </p>
      ) : null}

      {nextOffset !== null ? (
        <div className="flex justify-center">
          <button
            type="button"
            onClick={loadMore}
            disabled={loading}
            className="rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-900 disabled:cursor-not-allowed disabled:opacity-60"
          >
            {loading ? "Loading…" : "Load more stories"}
          </button>
        </div>
      ) : (
        <p className="text-center text-sm text-slate-500">
          You have reached the end of the feed.
        </p>
      )}
    </div>
  );
}
