"use client";

import { useCurrentUser } from "./use-current-user";
import { DisplayNameEditor } from "./display-name-editor";

/** Shows the signed-in user's display-name editor where no thread is present. */
export function DisplayNameCard() {
  const { data: user } = useCurrentUser();
  if (!user) return null;
  return (
    <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
      <DisplayNameEditor user={user} returnTo="/community" />
    </div>
  );
}