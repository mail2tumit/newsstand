"use client";

import { useMutation } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";

import { deletePost } from "@/lib/api/community";
import { CommunityScope } from "./community-scope";
import { MutationError } from "./mutation-error";
import { useCurrentUser } from "./use-current-user";

function PostOwnerActionsInner({ postId, authorId }: { postId: number; authorId: number }) {
  const router = useRouter();
  const { data: user } = useCurrentUser();
  const [confirming, setConfirming] = useState(false);

  const remove = useMutation({
    mutationFn: () => deletePost(postId),
    onSuccess: () => {
      router.push("/community");
    },
  });

  if (!user || user.id !== authorId) {
    return null;
  }

  return (
    <div className="flex flex-col gap-2">
      {confirming ? (
        <div className="flex flex-wrap items-center gap-2 rounded-xl border border-red-200 bg-red-50 p-3">
          <p className="text-sm text-red-800">Delete this post? This cannot be undone.</p>
          <button
            type="button"
            onClick={() => remove.mutate()}
            disabled={remove.isPending}
            className="rounded-full bg-red-700 px-4 py-2 text-sm font-semibold text-white hover:bg-red-800 disabled:opacity-60"
          >
            {remove.isPending ? "Deleting…" : "Delete"}
          </button>
          <button
            type="button"
            onClick={() => setConfirming(false)}
            disabled={remove.isPending}
            className="rounded-full px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-white disabled:opacity-60"
          >
            Cancel
          </button>
        </div>
      ) : (
        <button
          type="button"
          onClick={() => setConfirming(true)}
          className="w-fit rounded-full border border-red-200 px-4 py-2 text-sm font-semibold text-red-700 hover:bg-red-50"
        >
          Delete post
        </button>
      )}
      <MutationError error={remove.error} returnTo="/community" />
    </div>
  );
}

/** Author-only delete control for a post page, behind its own auth scope. */
export function PostOwnerActions({ postId, authorId }: { postId: number; authorId: number }) {
  return (
    <CommunityScope>
      <PostOwnerActionsInner postId={postId} authorId={authorId} />
    </CommunityScope>
  );
}
