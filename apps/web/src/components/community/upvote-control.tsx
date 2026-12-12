"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowUp } from "lucide-react";
import { useRef, useState } from "react";

import { setReaction, type CommentThreadResponse, type CommunityTarget } from "@/lib/api/community";
import { threadQueryKey } from "./community-types";
import { MutationError, SignInPrompt, isExpiredSession } from "./mutation-error";
import { TurnstileWidget, turnstileEnabled, type TurnstileHandle } from "./turnstile-widget";
import { CURRENT_USER_QUERY_KEY } from "./use-current-user";

interface UpvoteControlProps {
  target: CommunityTarget;
  count: number;
  upvoted: boolean;
  signedIn: boolean;
  returnTo: string;
}

/** The target's upvote toggle: optimistic count/state, rollback on failure. */
export function UpvoteControl({ target, count, upvoted, signedIn, returnTo }: UpvoteControlProps) {
  const queryClient = useQueryClient();
  const key = threadQueryKey(target);
  const [token, setToken] = useState<string | null>(null);
  const widgetRef = useRef<TurnstileHandle>(null);
  // Only setting an upvote waits for a Turnstile token; withdrawing is a
  // delete and the API does not gate it, so it never waits on the widget.
  const needsToken = turnstileEnabled() && signedIn;

  const mutation = useMutation({
    mutationFn: (next: boolean) => setReaction(target, next, token),
    onMutate: async (next) => {
      await queryClient.cancelQueries({ queryKey: key });
      const previous = queryClient.getQueryData<CommentThreadResponse>(key);
      if (previous) {
        queryClient.setQueryData(key, {
          ...previous,
          reactionCount: Math.max(0, previous.reactionCount + (next ? 1 : -1)),
          viewerUpvoted: next,
        });
      }
      return { previous };
    },
    onSuccess: (state) => {
      queryClient.setQueryData<CommentThreadResponse>(key, (current) => {
        return current ? { ...current, reactionCount: state.count, viewerUpvoted: state.upvoted } : current;
      });
    },
    onError: (error, _next, context) => {
      if (context?.previous) queryClient.setQueryData(key, context.previous);
      if (isExpiredSession(error)) void queryClient.invalidateQueries({ queryKey: CURRENT_USER_QUERY_KEY });
    },
    onSettled: () => {
      widgetRef.current?.reset();
      void queryClient.invalidateQueries({ queryKey: key });
    },
  });

  const label = `${count} ${count === 1 ? "upvote" : "upvotes"}`;

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-3">
        {signedIn ? (
          <button
            type="button"
            aria-pressed={upvoted}
            aria-label={upvoted ? `Withdraw your upvote (${label})` : `Upvote (${label})`}
            disabled={mutation.isPending || (!upvoted && needsToken && !token)}
            onClick={() => mutation.mutate(!upvoted)}
            className={upvoted
              ? "inline-flex items-center gap-1.5 rounded-full bg-emerald-800 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-900 disabled:opacity-60"
              : "inline-flex items-center gap-1.5 rounded-full border border-slate-300 px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-100 disabled:opacity-60"}
          >
            <ArrowUp aria-hidden="true" className="h-4 w-4" />
            <span aria-hidden="true">{count}</span>
            <span className="sr-only">{label}</span>
          </button>
        ) : (
          <>
            <span className="inline-flex items-center gap-1.5 text-sm text-slate-600">
              <ArrowUp aria-hidden="true" className="h-4 w-4 text-slate-400" />
              {label}
            </span>
            <SignInPrompt returnTo={returnTo} action="to upvote." />
          </>
        )}
      </div>
      {signedIn && needsToken ? <TurnstileWidget ref={widgetRef} onTokenChange={setToken} /> : null}
      <MutationError error={mutation.error} returnTo={returnTo} />
    </div>
  );
}
