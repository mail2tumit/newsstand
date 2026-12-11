import Link from "next/link";

import type { Article } from "@/lib/api/client";
import { formatPublished, leagueLabel } from "@/lib/articles";

/** One story in the feed: metadata, headline, summary and an optional image. */
export function ArticleCard({ article }: { article: Article }) {
  return (
    <article className="flex flex-col gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row">
      {article.imageUrl ? (
        // Outlet images come from arbitrary hosts, so they bypass the Image
        // optimizer; the feed only needs a small, non-critical thumbnail.
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={article.imageUrl}
          alt=""
          width={192}
          height={128}
          loading="lazy"
          className="h-40 w-full shrink-0 rounded-lg object-cover sm:h-24 sm:w-32"
        />
      ) : null}

      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
          <span className="rounded-full bg-emerald-50 px-2 py-0.5 font-medium text-emerald-800">
            {leagueLabel(article.league)}
          </span>
          <span>{article.source.name}</span>
          <span aria-hidden="true">·</span>
          <time dateTime={article.publishedAt}>{formatPublished(article.publishedAt)}</time>
        </div>

        <h3 className="mt-2 text-lg font-semibold leading-snug">
          <Link
            href={`/articles/${article.slug}`}
            className="text-slate-900 underline-offset-4 hover:text-emerald-800 hover:underline"
          >
            {article.title}
          </Link>
        </h3>

        {article.summary ? (
          <p className="mt-1 text-sm leading-relaxed text-slate-600">{article.summary}</p>
        ) : null}
      </div>
    </article>
  );
}
