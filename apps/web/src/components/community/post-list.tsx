"use client";

import Link from "next/link";
import { useState } from "react";

import {
  CommunityApiError,
  listPostsPage,
  type Post,
} from "@/lib/api/community";
import { stripBbcode } from "@/lib/bbcode";
import { AuthorBadge } from "./author-badge";

interface PostListProps {
  initialItems: Post[];
  initialNextOffset: number | null;
}

/** Newest-first list of Community posts with "load more" paging. */
export function PostList({ initialItems, initialNextOffset }: PostListProps) {
  const [items, setItems] = useState(initialItems);
  const [nextOffset, setNextOffset] = useState(initialNextOffset);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function loadMore() {
    if (nextOffset === null || loading) {
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const page = await listPostsPage({ offset: nextOffset });
      setItems((current) => {
        const seen = new Set(current.map((post) => post.id));
        return [...current, ...page.items.filter((post) => !seen.has(post.id))];
      });
      setNextOffset(page.nextOffset ?? null);
    } catch (err) {
      setError(
        err instanceof CommunityApiError
          ? err.message
          : "Could not load more posts. Please try again.",
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-6">
      <ul className="space-y-4">
        {items.map((post) => {
          const excerpt = stripBbcode(post.body).trim();
          return (
            <li key={post.id}>
              <article className="flex flex-col gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row">
                {post.imageUrl ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={post.imageUrl}
                    alt=""
                    width={256}
                    height={160}
                    referrerPolicy="no-referrer"
                    loading="lazy"
                    className="h-40 w-full shrink-0 rounded-lg object-cover sm:h-24 sm:w-32"
                  />
                ) : null}
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
                    <AuthorBadge author={post.author} />
                    <span aria-hidden="true">·</span>
                    <span>{post.readingMinutes} min read</span>
                  </div>
                  <h3 className="mt-2 text-lg font-semibold leading-snug text-slate-900">
                    <Link
                      href={`/community/${post.slug}`}
                      className="hover:text-emerald-800 hover:underline"
                    >
                      {post.title}
                    </Link>
                  </h3>
                  {excerpt ? (
                    <p className="mt-1 line-clamp-2 text-sm leading-relaxed text-slate-600">
                      {excerpt}
                    </p>
                  ) : null}
                </div>
              </article>
            </li>
          );
        })}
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
            {loading ? "Loading…" : "Load more posts"}
          </button>
        </div>
      ) : (
        <p className="text-center text-sm text-slate-500">
          You have reached the end of the Community posts.
        </p>
      )}
    </div>
  );
}
