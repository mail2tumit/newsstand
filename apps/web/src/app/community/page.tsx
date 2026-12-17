import type { Metadata } from "next";
import Link from "next/link";

import { CommunityScope } from "@/components/community/community-scope";
import { DisplayNameCard } from "@/components/community/display-name-card";
import { PostList } from "@/components/community/post-list";
import { listPosts } from "@/lib/api/client";

// Community renders per request so a new or deleted post is visible on the
// next load instead of waiting for an ISR window.
export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Community",
  description: "Original writing from readers, in BBCode, under three minutes read.",
};

export default async function CommunityPage() {
  const page = await listPosts();

  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-6 px-4 py-10 sm:px-6">
      <CommunityScope>
        <DisplayNameCard />
      </CommunityScope>

      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-widest text-emerald-800">
            Newsstand
          </p>
          <h1 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl">
            Community posts
          </h1>
          <p className="max-w-2xl text-slate-600">
            Original writing from readers, under three minutes read. Sign in to publish your own.
          </p>
        </div>
        <Link
          href="/community/new"
          className="rounded-full bg-emerald-800 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-900"
        >
          Write a post
        </Link>
      </header>

      <section aria-labelledby="latest-posts-heading" className="space-y-4">
        <h2
          id="latest-posts-heading"
          className="text-sm font-semibold uppercase tracking-wide text-slate-500"
        >
          Latest posts
        </h2>

        {page.items.length === 0 ? (
          <div className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center">
            <p className="font-medium text-slate-800">No posts yet.</p>
            <p className="mt-1 text-sm text-slate-600">
              Be the first to write one —{" "}
              <Link href="/community/new" className="text-emerald-800 underline">
                start a post
              </Link>
              .
            </p>
          </div>
        ) : (
          <PostList initialItems={page.items} initialNextOffset={page.nextOffset ?? null} />
        )}
      </section>
    </main>
  );
}
