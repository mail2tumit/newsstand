"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { usePathname } from "next/navigation";

import { logout, signInUrl } from "@/lib/api/community";
import { CommunityScope } from "./community-scope";
import { CURRENT_USER_QUERY_KEY, useCurrentUser } from "./use-current-user";

function NavAuthInner() {
  const pathname = usePathname() ?? "/";
  const queryClient = useQueryClient();
  const { data: user, isPending } = useCurrentUser();

  const logoutMutation = useMutation({
    mutationFn: logout,
    onSettled: () => {
      queryClient.setQueryData(CURRENT_USER_QUERY_KEY, null);
      // The article/match islands run in their own query scope; a full
      // reload resyncs them to the signed-out state.
      window.location.reload();
    },
  });

  if (isPending) {
    return <span className="inline-block px-2 py-1.5 text-xs text-slate-400" aria-hidden="true">…</span>;
  }

  if (!user) {
    return (
      <a
        href={signInUrl(pathname)}
        className="inline-block rounded-full bg-emerald-800 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-900"
      >
        Sign in
      </a>
    );
  }

  return (
    <span className="inline-flex items-center gap-2">
      {user.avatarUrl ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={user.avatarUrl} alt="" width={24} height={24} className="h-6 w-6 rounded-full object-cover" />
      ) : null}
      <span className="hidden max-w-32 truncate text-xs font-semibold text-slate-700 sm:inline" title={user.name}>
        {user.name}
      </span>
      <button
        type="button"
        onClick={() => logoutMutation.mutate()}
        disabled={logoutMutation.isPending}
        aria-label={`Sign out${user.name ? ` ${user.name}` : ""}`}
        className="inline-block rounded-full px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100 disabled:opacity-60"
      >
        {logoutMutation.isPending ? "Signing out…" : "Sign out"}
      </button>
    </span>
  );
}

/** Auth state for the shared navigation, with its own community scope. */
export function NavAuth() {
  return (
    <CommunityScope>
      <NavAuthInner />
    </CommunityScope>
  );
}
