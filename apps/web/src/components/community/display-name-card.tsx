"use client";

import { AnimalAvatarEditor } from "./animal-avatar-editor";
import { DisplayNameEditor } from "./display-name-editor";
import { SignInPrompt } from "./mutation-error";
import { useCurrentUser } from "./use-current-user";

/** Profile-card controls where no discussion thread is present. */
export function DisplayNameCard() {
  const { data: user } = useCurrentUser();

  if (!user) {
    return (
      <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
        <SignInPrompt returnTo="/community" action="to manage your profile." />
      </div>
    );
  }

  return (
    <div className="space-y-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5">
      <DisplayNameEditor user={user} returnTo="/community" />
      <div className="border-t border-slate-100 pt-4">
        <AnimalAvatarEditor user={user} returnTo="/community" />
      </div>
    </div>
  );
}
