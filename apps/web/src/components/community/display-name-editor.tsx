"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { setDisplayName, type CurrentUser } from "@/lib/api/community";
import { SignInPrompt } from "./mutation-error";
import { CURRENT_USER_QUERY_KEY } from "./use-current-user";

interface DisplayNameEditorProps {
  user: CurrentUser | null;
  returnTo: string;
}

/** Lets the signed-in viewer change their display name. */
export function DisplayNameEditor({ user, returnTo }: DisplayNameEditorProps) {
  const queryClient = useQueryClient();
  const [value, setValue] = useState(user?.name ?? "");
  const [editing, setEditing] = useState(false);

  const mutation = useMutation<CurrentUser, unknown, string>({
    mutationFn: setDisplayName,
    onSuccess: (updated) => {
      queryClient.setQueryData(CURRENT_USER_QUERY_KEY, updated);
      setValue(updated.name);
      setEditing(false);
      // The nav bar keeps its own query cache; reload to resync the name there.
      window.location.reload();
    },
  });

  if (!user) {
    return <SignInPrompt returnTo={returnTo} action="to set your name." />;
  }

  if (!editing) {
    return (
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
          Display name
        </span>
        <span className="text-sm font-semibold text-slate-900">{user.name}</span>
        <button
          type="button"
          onClick={() => {
            setValue(user.name);
            setEditing(true);
          }}
          className="rounded-full px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
        >
          Edit
        </button>
      </div>
    );
  }

  const trimmed = value.trim();
  const valid = trimmed.length >= 2 && trimmed.length <= 32;

  return (
    <form
      className="flex flex-wrap items-center gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        if (!valid || mutation.isPending) return;
        mutation.mutate(trimmed);
      }}
    >
      <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
        Display name
      </span>
      <input
        type="text"
        value={value}
        onChange={(event) => setValue(event.target.value)}
        disabled={mutation.isPending}
        minLength={2}
        maxLength={32}
        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-emerald-800 focus:outline-none focus:ring-1 focus:ring-emerald-800 disabled:opacity-60"
      />
      <button
        type="submit"
        disabled={!valid || mutation.isPending}
        className="rounded-full bg-emerald-800 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-900 disabled:opacity-60"
      >
        {mutation.isPending ? "Saving…" : "Save"}
      </button>
      <button
        type="button"
        onClick={() => {
          setValue(user.name);
          setEditing(false);
        }}
        disabled={mutation.isPending}
        className="rounded-full px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100 disabled:opacity-60"
      >
        Cancel
      </button>
      {mutation.isError ? (
        <span className="text-xs text-red-700">Could not save name.</span>
      ) : null}
    </form>
  );
}