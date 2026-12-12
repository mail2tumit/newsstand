"use client";

import { CommunityApiError, signInUrl } from "@/lib/api/community";

/** True when a mutation failed because the session is no longer valid. */
export function isExpiredSession(error: unknown): boolean {
  return error instanceof CommunityApiError && error.status === 401;
}

/** Reader-facing copy for a failed write, never the raw envelope alone. */
export function mutationErrorText(error: unknown): string {
  if (isExpiredSession(error)) {
    return "Your session has ended. Sign in again to finish — anything you typed is still here.";
  }
  if (error instanceof CommunityApiError) {
    return error.message;
  }
  return "Something went wrong. Please try again.";
}

export function MutationError({
  error,
  returnTo,
}: {
  error: unknown;
  returnTo: string;
}) {
  if (!error) {
    return null;
  }
  return (
    <p role="alert" className="text-sm text-red-700">
      {mutationErrorText(error)}{" "}
      {isExpiredSession(error) ? (
        <a href={signInUrl(returnTo)} className="font-semibold underline underline-offset-4">
          Sign in again
        </a>
      ) : null}
    </p>
  );
}

/** The sign-in prompt shown in place of write actions when signed out. */
export function SignInPrompt({ returnTo, action }: { returnTo: string; action: string }) {
  return (
    <p className="text-sm text-slate-600">
      <a
        href={signInUrl(returnTo)}
        className="font-semibold text-emerald-800 underline underline-offset-4 hover:text-emerald-900"
      >
        Sign in
      </a>{" "}
      {action}
    </p>
  );
}
