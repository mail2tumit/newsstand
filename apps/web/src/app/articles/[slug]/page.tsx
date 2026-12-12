import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { CommunitySection } from "@/components/community/community-section";
import { getArticle } from "@/lib/api/client";
import { formatPublished, leagueLabel } from "@/lib/articles";

// Story pages are cached on demand for the same 60-second window as the feed.
// Next streams this route, so a dead link renders the not-found UI with a 200
// status; the API's own /api/v1/articles/{slug} endpoint is what returns 404.
export const dynamic = "force-static";
export const revalidate = 60;

interface StoryPageProps {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: StoryPageProps): Promise<Metadata> {
  const { slug } = await params;
  const article = await getArticle(slug);

  if (!article) {
    // Resolving the slug here skips building the page body for a dead link.
    // The status is still 200 because the route streams; see the note above.
    notFound();
  }

  return {
    title: article.title,
    description: article.summary || `A football story from ${article.source.name}.`,
    alternates: { canonical: `/articles/${article.slug}` },
    openGraph: {
      type: "article",
      title: article.title,
      description: article.summary || undefined,
      publishedTime: article.publishedAt,
      images: article.imageUrl ? [{ url: article.imageUrl }] : undefined,
    },
  };
}

export default async function StoryPage({ params }: StoryPageProps) {
  const { slug } = await params;
  const article = await getArticle(slug);

  if (!article) {
    notFound();
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10 sm:px-6">
      <Link
        href="/articles"
        className="w-fit text-sm font-medium text-emerald-800 underline-offset-4 hover:underline"
      >
        ← Back to the feed
      </Link>

      <article className="space-y-5 rounded-xl border border-slate-200 bg-white p-5 shadow-sm sm:p-8">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
          <span className="rounded-full bg-emerald-50 px-2 py-0.5 font-medium text-emerald-800">
            {leagueLabel(article.league)}
          </span>
          <span className="font-medium text-slate-700">{article.source.name}</span>
          <span aria-hidden="true">·</span>
          <time dateTime={article.publishedAt}>{formatPublished(article.publishedAt)}</time>
        </div>

        <h1 className="text-3xl font-bold leading-tight tracking-tight text-slate-900 sm:text-4xl">
          {article.title}
        </h1>

        {article.imageUrl ? (
          // Outlet images live on arbitrary hosts; the story page shows them
          // as-is rather than routing them through the Next image optimizer.
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={article.imageUrl}
            alt=""
            width={1200}
            height={675}
            className="aspect-video w-full rounded-lg object-cover"
          />
        ) : null}

        <p className="whitespace-pre-line text-base leading-relaxed text-slate-700">
          {article.summary}
        </p>

        <a
          href={article.sourceUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="inline-flex items-center gap-2 rounded-full bg-emerald-800 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-900"
        >
          Read the full story at {article.source.name}
          <span aria-hidden="true">↗</span>
        </a>

        <p className="text-xs text-slate-500">
          Newsstand stores a summary and a link; the full article belongs to{" "}
          {article.source.name}.
        </p>
      </article>

      <CommunitySection target={{ kind: "article", slug: article.slug }} />
    </main>
  );
}
