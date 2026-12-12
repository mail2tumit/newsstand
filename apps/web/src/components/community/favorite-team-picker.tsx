"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  listTeams,
  setFavoriteTeam,
  type CommentThreadResponse,
  type CommunityTarget,
  type CurrentUser,
} from "@/lib/api/community";
import { SignInPrompt } from "./mutation-error";
import { CURRENT_USER_QUERY_KEY } from "./use-current-user";
import { threadQueryKey } from "./community-types";

interface FavoriteTeamPickerProps {
  user: CurrentUser | null;
  target: CommunityTarget;
  returnTo: string;
}

/**
 * Picker for the signed-in viewer's favourite Team.
 * - Signed in: a team select fed by the teams list, with a "None" clear option.
 *   The choice applies optimistically (badge appears on the viewer's own
 *   comments immediately), rolls back on error, and is confirmed by
 *   invalidating ["community","me"] and the thread query.
 * - Signed out: a sign-in prompt in place of the picker.
 */
export function FavoriteTeamPicker({
  user,
  target,
  returnTo,
}: FavoriteTeamPickerProps) {
  const queryClient = useQueryClient();
  const threadKey = threadQueryKey(target);

  const teamsQuery = useQuery({
    queryKey: ["community", "teams"],
    queryFn: listTeams,
  });

  const currentTeamId = user?.favoriteTeam?.id ?? null;
  const teams = teamsQuery.data ?? [];
  const currentTeam = teams.find((t) => t.id === currentTeamId) ?? null;

  const mutation = useMutation<CurrentUser, unknown, number | null>({
    mutationFn: setFavoriteTeam,
    onMutate: async (teamId) => {
      await queryClient.cancelQueries({ queryKey: CURRENT_USER_QUERY_KEY });
      const previousUser = queryClient.getQueryData<CurrentUser | null>(
        CURRENT_USER_QUERY_KEY,
      );
      const team = teamId ? teams.find((t) => t.id === teamId) ?? null : null;

      // Optimistically update the viewer record so the composer/badge reflect
      // the choice immediately.
      if (previousUser) {
        queryClient.setQueryData(CURRENT_USER_QUERY_KEY, {
          ...previousUser,
          favoriteTeam: team,
        });
      }

      // Optimistically update the badge on every one of the viewer's comments
      // in the thread, so the badge appears/disappears beside their name
      // straight away.
      const previousThread =
        queryClient.getQueryData<CommentThreadResponse>(threadKey);
      if (previousThread) {
        queryClient.setQueryData(threadKey, {
          ...previousThread,
          comments: previousThread.comments.map((c) => ({
            ...c,
            author: c.mine ? { ...c.author, favoriteTeam: team } : c.author,
            replies: c.replies.map((r) => ({
              ...r,
              author: r.mine ? { ...r.author, favoriteTeam: team } : r.author,
            })),
          })),
        });
      }

      return { previousUser, previousThread, team };
    },
    onError: (_error, _teamId, context) => {
      const ctx = context as { previousUser: CurrentUser | null; previousThread: CommentThreadResponse | null } | undefined;
      if (ctx?.previousUser != null) {
        queryClient.setQueryData(CURRENT_USER_QUERY_KEY, ctx.previousUser);
      }
      if (ctx?.previousThread) {
        queryClient.setQueryData(threadKey, ctx.previousThread);
      }
    },
    onSettled: () => {
      // Confirm against the server and refresh the viewer record + thread.
      void queryClient.invalidateQueries({ queryKey: CURRENT_USER_QUERY_KEY });
      void queryClient.invalidateQueries({ queryKey: threadKey });
    },
  });

  if (!user) {
    return <SignInPrompt returnTo={returnTo} action="to pick a favourite team." />;
  }

  const handleChange = (event: React.ChangeEvent<HTMLSelectElement>) => {
    const raw = event.target.value;
    // The "None" option carries an empty value: clearing must send null
    // (Number("") is 0, which the API rightly rejects as an unknown team).
    mutation.mutate(raw === "" ? null : Number(raw));
  };

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
          Favourite team
        </span>
        <select
          value={currentTeamId ?? ""}
          onChange={handleChange}
          disabled={mutation.isPending || teamsQuery.isPending}
          className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-emerald-800 focus:outline-none focus:ring-1 focus:ring-emerald-800 disabled:opacity-60"
        >
          <option value="">None</option>
          {teams.map((team) => (
            <option key={team.id} value={String(team.id)}>
              {team.name}
            </option>
          ))}
        </select>
        {mutation.isPending ? <span className="text-xs text-slate-400">Saving…</span> : null}
      </div>
      {teamsQuery.isError ? (
        <p role="alert" className="text-sm text-red-700">
          The team list could not be loaded.
        </p>
      ) : null}
      {teamsQuery.isPending && teams.length === 0 ? (
        <p className="text-xs text-slate-500">Loading teams…</p>
      ) : null}
      <p className="text-xs text-slate-600">
        Showing{" "}
        <span className="font-semibold text-slate-900">
          {currentTeam ? currentTeam.name : "no favourite team"}
        </span>{" "}
        beside your name on your comments.
      </p>
    </div>
  );
}
