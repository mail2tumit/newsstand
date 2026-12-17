import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { AuthorBadge } from "@/components/community/author-badge";
import { PostOwnerActions } from "@/components/community/post-owner-actions";
import { getPost } from "@/lib/api/client";
import { formatPublished } from "@/lib/articles";
import { hasVideoEmbed, renderBbcode, stripBbcode } from "@/lib/bbcode";

// Post pages render per request so a just-published slug never 404s and a
// deleted post disappears immediately.
export const dynamic = "force-dynamic";

interface PostPageProps {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: PostPageProps): Promise<Metadata> {
  const { slug } = await params;
  const post = await getPost(slug);
  if (!post) {
    notFound();
  }
  const excerpt = stripBbcode(post.body).trim().slice(0, 160);
  return {
    title: post.title,
    description: excerpt || `A Community post by ${post.author.name}.`,
    alternates: { canonical: `/community/${post.slug}` },
  };
}

export default async function PostPage({ params }: PostPageProps) {
  const { slug } = await params;
  const post = await getPost(slug);
  if (!post) {
    notFound();
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10 sm:px-6">
      <Link
        href="/community"
        className="w-fit text-sm font-medium text-emerald-800 underline-offset-4 hover:underline"
      >
        ← Back to Community
      </Link>

      <article className="space-y-5 rounded-xl border border-slate-200 bg-white p-5 shadow-sm sm:p-8">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
          <AuthorBadge author={post.author} />
          <span aria-hidden="true">·</span>
          <time dateTime={post.createdAt}>{formatPublished(post.createdAt)}</time>
          <span aria-hidden="true">·</span>
          <span>{post.readingMinutes} min read</span>
        </div>

        <h1 className="text-3xl font-bold leading-tight tracking-tight text-slate-900 sm:text-4xl">
          {post.title}
        </h1>

        {post.imageUrl ? (
          // Cover images live on arbitrary hosts; show them as-is with no
          // referrer rather than routing through the Next image optimizer.
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={post.imageUrl}
            alt=""
            width={1200}
            height={675}
            referrerPolicy="no-referrer"
            loading="lazy"
            className="aspect-video w-full rounded-lg object-cover"
          />
        ) : null}

        <div
          className="text-base leading-relaxed text-slate-800"
          dangerouslySetInnerHTML={{ __html: renderBbcode(post.body) }}
        />

        {hasVideoEmbed(post.body) ? (
          <p className="text-xs text-slate-500">
            Video embeds load from YouTube, TikTok, or Facebook, which may set cookies.
          </p>
        ) : null}

        {post.referenceUrl ? (
          <p className="border-t border-slate-100 pt-4 text-sm">
            <a
              href={post.referenceUrl}
              target="_blank"
              rel="noopener noreferrer nofollow"
              className="font-medium text-emerald-800 underline underline-offset-2"
            >
              Reference link ↗
            </a>
          </p>
        ) : null}
      </article>

      <PostOwnerActions postId={post.id} authorId={post.author.id} />
    </main>
  );
}
