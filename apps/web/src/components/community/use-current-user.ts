"use client";

import { useQuery } from "@tanstack/react-query";

import { getCurrentUser, type CurrentUser } from "@/lib/api/community";

export const CURRENT_USER_QUERY_KEY = ["community", "me"] as const;

/**
 * The signed-in reader, or null when signed out. A 401 from the who-am-I
 * read is the normal signed-out state, never an error.
 */
export function useCurrentUser() {
  return useQuery<CurrentUser | null>({
    queryKey: CURRENT_USER_QUERY_KEY,
    queryFn: getCurrentUser,
  });
}
