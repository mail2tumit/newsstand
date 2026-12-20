"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";

import { UserAvatar } from "@/components/avatar";
import { setAvatarSeed, type CurrentUser } from "@/lib/api/community";
import {
  animalAvatarSvg,
  avatarSeedFor,
  randomHiddenSuffix,
} from "@/lib/avatar";
import { MutationError, SignInPrompt } from "./mutation-error";
import { CURRENT_USER_QUERY_KEY } from "./use-current-user";

interface AnimalAvatarEditorProps {
  user: CurrentUser | null;
  returnTo: string;
}

/**
 * Variant A, now backed by the API: the User changes their display name in
 * the sibling editor, re-rolls a hidden suffix with Random, then chooses the
 * Animal Avatar or resets to their Google profile picture. Only the suffix
 * is saved; the generator runs here in the browser from name + suffix.
 */
export function AnimalAvatarEditor({ user, returnTo }: AnimalAvatarEditorProps) {
  const queryClient = useQueryClient();
  const [draftSuffix, setDraftSuffix] = useState(
    () => user?.avatarSeed || randomHiddenSuffix(),
  );
  const savedSeed = user?.avatarSeed ?? null;

  // The signed-in User arrives after mount; adopt their saved suffix without
  // ever putting it in visible text.
  useEffect(() => {
    setDraftSuffix(user?.avatarSeed || randomHiddenSuffix());
  }, [user?.id, user?.avatarSeed]);

  const displayName = user?.name ?? "";
  const previewSeed = avatarSeedFor(displayName, draftSuffix);
  const previewSvg = useMemo(
    () => animalAvatarSvg(previewSeed, 96),
    [previewSeed],
  );

  const mutation = useMutation<CurrentUser, unknown, string | null>({
    mutationFn: setAvatarSeed,
    onSuccess: (updated) => {
      queryClient.setQueryData(CURRENT_USER_QUERY_KEY, updated);
      setDraftSuffix(updated.avatarSeed || randomHiddenSuffix());
      // The nav owns a separate query scope; reload to resync it just as the
      // display-name editor does after its save settles.
      window.location.reload();
    },
  });

  if (!user) {
    return (
      <SignInPrompt returnTo={returnTo} action="to choose an animal avatar." />
    );
  }

  const pendingChoice = draftSuffix !== savedSeed;
  const busy = mutation.isPending;

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center gap-4">
        <UserAvatar
          displayName={user.name}
          avatarUrl={user.avatarUrl}
          avatarSeed={savedSeed}
          size={56}
        />
        <div className="space-y-1">
          <p className="text-sm font-semibold text-slate-900">{user.name}</p>
          <span
            className={`inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs font-semibold ${
              savedSeed
                ? "bg-emerald-50 text-emerald-800"
                : "bg-slate-100 text-slate-700"
            }`}
          >
            <span
              className={`h-1.5 w-1.5 rounded-full ${
                savedSeed ? "bg-emerald-600" : "bg-slate-500"
              }`}
            />
            {savedSeed
              ? "Using animal avatar"
              : "Using Google profile picture"}
          </span>
          <p className="text-xs text-slate-500">
            Your Google profile picture stays as the reset target.
          </p>
        </div>
      </div>

      <div className="grid items-start gap-4 sm:grid-cols-[96px_1fr]">
        <div className="flex flex-col items-center gap-2">
          <div className="rounded-xl border border-slate-200 bg-slate-50 p-2">
            <span
              className="inline-block overflow-hidden rounded-full"
              style={{ width: 96, height: 96 }}
              dangerouslySetInnerHTML={{ __html: previewSvg }}
            />
          </div>
          <span className="text-center text-xs text-slate-500">
            Preview for “{user.name}”
          </span>
        </div>

        <div className="space-y-3">
          <div>
            <p className="text-sm font-semibold text-slate-900">Animal avatar</p>
            <p className="mt-1 text-xs text-slate-600">
              Generated from your display name plus a stored random suffix. The
              suffix is hidden — you only choose the name and the picture.
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => setDraftSuffix(randomHiddenSuffix())}
              disabled={busy}
              title="Re-roll the animal picture; your display name stays the same"
              className="rounded-full border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
            >
              Random animal
            </button>
            <button
              type="button"
              onClick={() => mutation.mutate(draftSuffix)}
              disabled={!pendingChoice || busy}
              className="rounded-full bg-emerald-800 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-900 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {busy ? "Saving…" : "Use this avatar"}
            </button>
            <button
              type="button"
              onClick={() => mutation.mutate(null)}
              disabled={!savedSeed || busy}
              className="rounded-full border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
            >
              Reset to Google photo
            </button>
          </div>

          {busy ? (
            <span aria-live="polite" className="text-xs text-slate-500">
              Saving…
            </span>
          ) : null}
          <MutationError error={mutation.error} returnTo={returnTo} />
          <p className="text-xs text-slate-500">
            Changing your display name keeps the same hidden suffix, so the
            animal picture changes with the name.
          </p>
        </div>
      </div>
    </div>
  );
}
