"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef, useState, type FormEvent } from "react";

import {
  createComment,
  type CommentThreadResponse,
  type CommunityTarget,
  type CurrentUser,
} from "@/lib/api/community";
import { insertComment, optimisticComment, threadQueryKey } from "./community-types";
import { MutationError, isExpiredSession } from "./mutation-error";
import { TurnstileWidget, turnstileEnabled, type TurnstileHandle } from "./turnstile-widget";
import { CURRENT_USER_QUERY_KEY } from "./use-current-user";

let tempIdCounter = 0;

interface CreateVariables {
  body: string;
  parentId: number | null;
  turnstileToken: string | null;
  author: CurrentUser;
}

/**
 * Post/reply mutation with an optimistic insert. On failure the optimistic
 * comment is removed and the thread refetched; the composer keeps its text.
 */
export function useCreateComment(target: CommunityTarget) {
  const queryClient = useQueryClient();
  const key = threadQueryKey(target);

  return useMutation({
    mutationFn: ({ body, parentId, turnstileToken }: CreateVariables) =>
      createComment(target, { body, parentId, turnstileToken }),
    onMutate: async (variables) => {
      await queryClient.cancelQueries({ queryKey: key });
      const previous = queryClient.getQueryData<CommentThreadResponse>(key);
      tempIdCounter -= 1;
      const optimistic = optimisticComment(
        tempIdCounter,
        variables.body,
        variables.author,
        variables.parentId,
      );
      if (previous) {
        queryClient.setQueryData(key, insertComment(previous, optimistic));
      }
      return { previous };
    },
    onError: (error, _variables, context) => {
      if (context?.previous) {
        queryClient.setQueryData(key, context.previous);
      }
      if (isExpiredSession(error)) {
        void queryClient.invalidateQueries({ queryKey: CURRENT_USER_QUERY_KEY });
      }
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: key });
    },
  });
}

interface CommentComposerProps {
  target: CommunityTarget;
  author: CurrentUser;
  parentId: number | null;
  returnTo: string;
  placeholder: string;
  submitLabel: string;
  onPosted?: () => void;
  onCancel?: () => void;
}

/** A Turnstile-gated composer; typed text survives a rejected post. */
export function CommentComposer({
  target,
  author,
  parentId,
  returnTo,
  placeholder,
  submitLabel,
  onPosted,
  onCancel,
}: CommentComposerProps) {
  const [body, setBody] = useState("");
  const [token, setToken] = useState<string | null>(null);
  const [localError, setLocalError] = useState<string | null>(null);
  const widgetRef = useRef<TurnstileHandle>(null);
  const create = useCreateComment(target);
  const needsToken = turnstileEnabled();

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    const trimmed = body.trim();
    if (!trimmed) {
      setLocalError("Write something first.");
      return;
    }
    if (needsToken && !token) {
      setLocalError("Please complete the bot check, then post again.");
      return;
    }
    setLocalError(null);
    create.mutate(
      { body: trimmed, parentId, turnstileToken: token, author },
      {
        onSuccess: () => {
          setBody("");
          widgetRef.current?.reset();
          onPosted?.();
        },
        onError: () => {
          // Keep `body` untouched so none of the reader's text is lost.
          widgetRef.current?.reset();
        },
      },
    );
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-3">
      <label className="block">
        <span className="sr-only">{placeholder}</span>
        <textarea
          value={body}
          onChange={(event) => setBody(event.target.value)}
          placeholder={placeholder}
          rows={parentId === null ? 3 : 2}
          maxLength={2000}
          className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-emerald-800 focus:outline-none focus:ring-1 focus:ring-emerald-800"
        />
      </label>
      <TurnstileWidget ref={widgetRef} onTokenChange={setToken} />
      {localError ? (
        <p role="alert" className="text-sm text-red-700">{localError}</p>
      ) : (
        <MutationError error={create.error} returnTo={returnTo} />
      )}
      <div className="flex flex-wrap items-center gap-2">
        <button
          type="submit"
          disabled={create.isPending}
          className="rounded-full bg-emerald-800 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-900 disabled:opacity-60"
        >
          {create.isPending ? "Posting…" : submitLabel}
        </button>
        {onCancel ? (
          <button
            type="button"
            onClick={onCancel}
            className="rounded-full px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-100"
          >
            Cancel
          </button>
        ) : null}
      </div>
    </form>
  );
}
