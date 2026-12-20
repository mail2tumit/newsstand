"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";

import {
  deleteComment,
  updateComment,
  type CommentThreadResponse,
  type CommunityComment,
  type CommunityTarget,
  type CurrentUser,
} from "@/lib/api/community";
import { formatPublished } from "@/lib/articles";
import { CommentComposer } from "./comment-composer";
import { UserAvatar } from "@/components/avatar";
import { removeComment, threadQueryKey, updateCommentBody } from "./community-types";
import { MutationError, isExpiredSession } from "./mutation-error";
import { CURRENT_USER_QUERY_KEY } from "./use-current-user";

function AuthorBadge({ comment }: { comment: CommunityComment }) {
  const { author } = comment;
  const team = author.favoriteTeam;
  return (
    <span className="flex flex-wrap items-center gap-2">
      <UserAvatar
        displayName={author.name}
        avatarUrl={author.avatarUrl ?? null}
        avatarSeed={author.avatarSeed ?? null}
        size={24}
        className="h-6 w-6 rounded-full"
      />
      <span className="text-sm font-semibold text-slate-900">{author.name}</span>
      {team ? (
        <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-800" title={`Favourite team: ${team.name}`}>
          {team.crestUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={team.crestUrl} alt="" width={14} height={14} className="h-3.5 w-3.5 object-contain" />
          ) : null}
          {team.shortName ?? team.name}
        </span>
      ) : null}
    </span>
  );
}

interface CommentItemProps {
  comment: CommunityComment;
  target: CommunityTarget;
  user: CurrentUser | null;
  returnTo: string;
  isReply: boolean;
  replyOpen: boolean;
  onToggleReply: () => void;
  onReplyPosted: () => void;
}

/** One comment (or, at depth two, one reply) with its labelled actions. */
export function CommentItem({
  comment, target, user, returnTo, isReply, replyOpen, onToggleReply, onReplyPosted,
}: CommentItemProps) {
  const queryClient = useQueryClient();
  const key = threadQueryKey(target);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(comment.body);
  const [editError, setEditError] = useState<unknown>(null);
  const [deleteError, setDeleteError] = useState<unknown>(null);

  const editMutation = useMutation({
    mutationFn: (body: string) => updateComment(comment.id, { body }),
    onMutate: async (body) => {
      await queryClient.cancelQueries({ queryKey: key });
      const previous = queryClient.getQueryData<CommentThreadResponse>(key);
      if (previous) queryClient.setQueryData(key, updateCommentBody(previous, comment.id, body));
      return { previous };
    },
    onError: (error, _body, context) => {
      if (context?.previous) queryClient.setQueryData(key, context.previous);
      setEditError(error);
      if (isExpiredSession(error)) void queryClient.invalidateQueries({ queryKey: CURRENT_USER_QUERY_KEY });
    },
    onSettled: () => void queryClient.invalidateQueries({ queryKey: key }),
  });

  const deleteMutation = useMutation({
    mutationFn: () => deleteComment(comment.id),
    onMutate: async () => {
      await queryClient.cancelQueries({ queryKey: key });
      const previous = queryClient.getQueryData<CommentThreadResponse>(key);
      if (previous) queryClient.setQueryData(key, removeComment(previous, comment.id));
      return { previous };
    },
    onError: (error, _vars, context) => {
      if (context?.previous) queryClient.setQueryData(key, context.previous);
      setDeleteError(error);
      if (isExpiredSession(error)) void queryClient.invalidateQueries({ queryKey: CURRENT_USER_QUERY_KEY });
    },
    onSettled: () => void queryClient.invalidateQueries({ queryKey: key }),
  });

  function startEdit() { setDraft(comment.body); setEditError(null); setEditing(true); }

  function submitEdit(event: FormEvent) {
    event.preventDefault();
    const trimmed = draft.trim();
    if (!trimmed) { setEditError(new Error("A comment cannot be empty.")); return; }
    editMutation.mutate(trimmed, { onSuccess: () => setEditing(false) });
  }

  const authorLabel = comment.author.name;

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <AuthorBadge comment={comment} />
        <span aria-hidden="true" className="text-slate-300">·</span>
        <time dateTime={comment.createdAt} className="text-xs text-slate-500">
          {formatPublished(comment.createdAt)}
        </time>
        {comment.editedAt ? <span className="text-xs text-slate-400">(edited)</span> : null}
      </div>

      {editing ? (
        <form onSubmit={submitEdit} className="space-y-2">
          <label className="block">
            <span className="sr-only">Edit your comment</span>
            <textarea value={draft} onChange={(e) => setDraft(e.target.value)} rows={3} maxLength={2000} className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900 focus:border-emerald-800 focus:outline-none focus:ring-1 focus:ring-emerald-800" />
          </label>
          <MutationError error={editError} returnTo={returnTo} />
          <div className="flex gap-2">
            <button type="submit" disabled={editMutation.isPending} className="rounded-full bg-emerald-800 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-900 disabled:opacity-60">
              {editMutation.isPending ? "Saving…" : "Save"}
            </button>
            <button type="button" onClick={() => setEditing(false)} className="rounded-full px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-100">Cancel</button>
          </div>
        </form>
      ) : (
        <p className="whitespace-pre-line text-sm leading-relaxed text-slate-800">{comment.body}</p>
      )}

      <MutationError error={deleteError} returnTo={returnTo} />

      <div className="flex flex-wrap gap-1">
        {!isReply && user ? (
          <button type="button" onClick={onToggleReply} aria-expanded={replyOpen} aria-label={`Reply to ${authorLabel}'s comment`} className="rounded-full px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100">
            Reply
          </button>
        ) : null}
        {comment.mine && !editing ? (
          <>
            <button type="button" onClick={startEdit} aria-label={`Edit your comment by ${authorLabel}`} className="rounded-full px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100">Edit</button>
            <button type="button" onClick={() => { setDeleteError(null); deleteMutation.mutate(); }} disabled={deleteMutation.isPending} aria-label={`Delete your comment by ${authorLabel}`} className="rounded-full px-3 py-1.5 text-xs font-semibold text-red-700 hover:bg-red-50 disabled:opacity-60">
              {deleteMutation.isPending ? "Deleting…" : "Delete"}
            </button>
          </>
        ) : null}
      </div>

      {!isReply && replyOpen && user ? (
        <div className="pl-4 sm:pl-6">
          <CommentComposer target={target} author={user} parentId={comment.id} returnTo={returnTo} placeholder={`Reply to ${authorLabel}`} submitLabel="Post reply" onPosted={onReplyPosted} onCancel={onToggleReply} />
        </div>
      ) : null}

      {!isReply && comment.replies.length > 0 ? (
        <ul className="space-y-3 border-l-2 border-slate-100 pl-4 sm:pl-6" aria-label={`Replies to ${authorLabel}`}>
          {comment.replies.map((reply) => (
            <li key={reply.id}>
              <CommentItem comment={reply} target={target} user={user} returnTo={returnTo} isReply replyOpen={false} onToggleReply={() => {}} onReplyPosted={() => {}} />
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  );
}
