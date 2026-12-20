"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { usePathname } from "next/navigation";
import { useState } from "react";

import {
  listComments,
  type CommentThreadResponse,
  type CommunityTarget,
} from "@/lib/api/community";
import { CommentComposer } from "./comment-composer";
import { CommentItem } from "./comment-item";
import { CommunityScope } from "./community-scope";
import { threadQueryKey } from "./community-types";
import { DisplayNameEditor } from "./display-name-editor";
import { AnimalAvatarEditor } from "./animal-avatar-editor";
import { FavoriteTeamPicker } from "./favorite-team-picker";
import { MutationError, SignInPrompt } from "./mutation-error";
import { UpvoteControl } from "./upvote-control";
import { useCurrentUser } from "./use-current-user";

function CommunitySectionInner({ target }: { target: CommunityTarget }) {
  const pathname = usePathname() ?? "/";
  const userQuery = useCurrentUser();
  const user = userQuery.data ?? null;
  const [openReplyId, setOpenReplyId] = useState<number | null>(null);
  const queryClient = useQueryClient();
  const key = threadQueryKey(target);

  const threadQuery = useQuery({
    queryKey: key,
    queryFn: () => {
      // Preserve pages merged in by "load more": whatever refetch runs
      // (initial load, or a mutation settle) asks for at least as many
      // top-level comments as are currently shown. The API clamps the
      // limit, so very deep threads still page via load-more offsets.
      const loaded =
        queryClient.getQueryData<CommentThreadResponse>(key)?.comments.length ?? 20;
      return listComments(target, { limit: Math.max(20, loaded) });
    },
  });

  const loadMore = useMutation({
    mutationFn: (offset: number) => listComments(target, { offset }),
    onSuccess: (page) => {
      queryClient.setQueryData<CommentThreadResponse>(key, (current) => {
        if (!current) {
          return current;
        }
        const seen = new Set(current.comments.map((c) => c.id));
        return {
          ...current,
          comments: [
            ...current.comments,
            ...page.comments.filter((c) => !seen.has(c.id)),
          ],
          hasMore: page.hasMore,
          nextOffset: page.nextOffset ?? null,
          reactionCount: page.reactionCount,
          viewerUpvoted: page.viewerUpvoted,
        };
      });
    },
  });

  const thread = threadQuery.data;

  return (
    <section aria-labelledby="community-heading" className="space-y-6 rounded-xl border border-slate-200 bg-white p-5 shadow-sm sm:p-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="community-heading" className="text-xl font-bold tracking-tight text-slate-900">
          Discussion
        </h2>
        {thread ? (
          <UpvoteControl
            target={target}
            count={thread.reactionCount}
            upvoted={thread.viewerUpvoted}
            signedIn={Boolean(user)}
            returnTo={pathname}
          />
        ) : null
}      </div>

      {user ? (
        <CommentComposer
          target={target}
          author={user}
          parentId={null}
          returnTo={pathname}
          placeholder="Join the discussion"
          submitLabel="Post comment"
        />
      ) : userQuery.isPending ? null : (
        <SignInPrompt returnTo={pathname} action="to comment." />
      )}

      <DisplayNameEditor user={user} returnTo={pathname} />

      <FavoriteTeamPicker user={user} target={target} returnTo={pathname} />

      {user ? (
        <div className="border-t border-slate-100 pt-4">
          <AnimalAvatarEditor user={user} returnTo={pathname} />
        </div>
      ) : null
}
      {threadQuery.isPending ? (
        <div aria-busy="true" className="space-y-3">
          <p className="text-sm text-slate-500">Loading the discussion…</p>
          <div className="h-16 animate-pulse rounded-lg bg-slate-100" />
          <div className="h-16 animate-pulse rounded-lg bg-slate-100" />
        </div>
      ) : threadQuery.isError ? (
        <div role="alert" className="space-y-2">
          <p className="text-sm text-red-700">The discussion could not be loaded.</p>
          <button
            type="button"
            onClick={() => void threadQuery.refetch()}
            className="rounded-full bg-emerald-800 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-900"
          >
            Try again
          </button>
        </div>
      ) : thread && thread.comments.length === 0 ? (
        <p className="text-sm text-slate-600">
          {user ? "Be the first to comment." : "No comments yet. Sign in to be the first to comment."}
        </p>
      ) : thread ? (
        <ul className="space-y-5">
          {thread.comments.map((comment) => (
            <li key={comment.id}>
              <CommentItem
                comment={comment}
                target={target}
                user={user}
                returnTo={pathname}
                isReply={false}
                replyOpen={openReplyId === comment.id}
                onToggleReply={() => setOpenReplyId((current) => (current === comment.id ? null : comment.id))}
                onReplyPosted={() => setOpenReplyId(null)}
              />
            </li>
          ))}
        </ul>
      ) : null
}
      {thread?.hasMore ? (
        <div className="space-y-2">
          <button
            type="button"
            disabled={loadMore.isPending}
            onClick={() =>
              loadMore.mutate(thread.nextOffset ?? thread.comments.length)
            }
            className="rounded-full border border-slate-300 px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-100 disabled:opacity-60"
          >
            {loadMore.isPending ? "Loading…" : "Load more comments"}
          </button>
          <MutationError error={loadMore.error} returnTo={pathname} />
          <p className="text-xs text-slate-500">
            Showing the first {thread.comments.length} comments.
          </p>
        </div>
      ) : null
}    </section>
  );
}

/**
 * The community island for one target (Article slug or match ID): thread,
 * composer, replies, edits, and the upvote toggle, behind its own
 * TanStack Query scope so page-level ISR never touches authenticated data.
 */
export function CommunitySection({ target }: { target: CommunityTarget }) {
  return (
    <CommunityScope>
      <CommunitySectionInner target={target} />
    </CommunityScope>
  );
}
