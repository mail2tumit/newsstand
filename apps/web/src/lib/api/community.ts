import type { components } from "./schema";

export type CurrentUser = components["schemas"]["CurrentUser"];
export type CommentAuthor = components["schemas"]["CommentAuthor"];
export type CommunityComment = components["schemas"]["CommunityComment"];
export type CommentThreadResponse = components["schemas"]["CommentThreadResponse"];
export type CreateCommentRequest = components["schemas"]["CreateCommentRequest"];
export type UpdateCommentRequest = components["schemas"]["UpdateCommentRequest"];
export type ReactionState = components["schemas"]["ReactionState"];
export type ErrorResponse = components["schemas"]["ErrorResponse"];
export type Post = components["schemas"]["Post"];
export type PostPage = components["schemas"]["PostListResponse"];
export type CreatePostRequest = components["schemas"]["CreatePostRequest"];
export type UploadImageResponse = components["schemas"]["UploadImageResponse"];

/**
 * A community target: an Article by slug, or a match by ID. The community
 * islands take this discriminated target so the same components serve both
 * the article page (ticket 05) and the match page (ticket 06).
 */
export type CommunityTarget =
  | { kind: "article"; slug: string }
  | { kind: "match"; id: number };

export function communityTargetKey(target: CommunityTarget): string {
  return target.kind === "article" ? `article:${target.slug}` : `match:${target.id}`;
}

function commentsPath(target: CommunityTarget): string {
  return target.kind === "article"
    ? `/api/v1/articles/${encodeURIComponent(target.slug)}/comments`
    : `/api/v1/matches/${target.id}/comments`;
}

function reactionPath(target: CommunityTarget): string {
  return target.kind === "article"
    ? `/api/v1/articles/${encodeURIComponent(target.slug)}/reaction`
    : `/api/v1/matches/${target.id}/reaction`;
}

/** Error carrying the API status and envelope message, for UI copy. */
export class CommunityApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code?: string,
  ) {
    super(message);
    this.name = "CommunityApiError";
  }
}

/**
 * Browser fetch against the same-origin `/api/v1/*` rewrite. Never uses the
 * server client's ISR `next.revalidate` option, so no authenticated response
 * is ever served from the page cache; `cache: "no-store"` keeps it explicit.
 */
async function communityRequest<T>(
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const response = await fetch(path, {
    ...init,
    cache: "no-store",
    credentials: "same-origin",
    headers: {
      "Content-Type": "application/json",
      ...init.headers,
    },
  });

  if (!response.ok) {
    let message = `Request failed (${response.status})`;
    let code: string | undefined;
    try {
      const body = (await response.json()) as ErrorResponse;
      if (body.message) {
        message = body.message;
      }
      code = body.code;
    } catch {
      // Non-JSON error body: keep the generic message above.
    }
    throw new CommunityApiError(message, response.status, code);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return (await response.json()) as T;
}

/** The Google sign-in URL, returning the reader to `returnTo` afterwards. */
export function signInUrl(returnTo: string): string {
  return `/api/v1/auth/google/login?returnTo=${encodeURIComponent(returnTo)}`;
}

/** Who is signed in, or null when signed out (the who-am-I read's 401). */
export async function getCurrentUser(): Promise<CurrentUser | null> {
  try {
    return await communityRequest<CurrentUser>("/api/v1/auth/me");
  } catch (error) {
    if (error instanceof CommunityApiError && error.status === 401) {
      return null;
    }
    throw error;
  }
}

export function logout(): Promise<void> {
  return communityRequest<void>("/api/v1/auth/logout", { method: "POST" });
}

export function listComments(
  target: CommunityTarget,
  { limit = 20, offset = 0 }: { limit?: number; offset?: number } = {},
): Promise<CommentThreadResponse> {
  const params = new URLSearchParams({ limit: String(limit), offset: String(offset) });
  return communityRequest<CommentThreadResponse>(`${commentsPath(target)}?${params}`);
}

export function createComment(
  target: CommunityTarget,
  body: CreateCommentRequest,
): Promise<CommunityComment> {
  return communityRequest<CommunityComment>(commentsPath(target), {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function updateComment(
  commentId: number,
  body: UpdateCommentRequest,
): Promise<CommunityComment> {
  return communityRequest<CommunityComment>(`/api/v1/comments/${commentId}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
}

export function deleteComment(commentId: number): Promise<void> {
  return communityRequest<void>(`/api/v1/comments/${commentId}`, { method: "DELETE" });
}

/** Sets (PUT) or withdraws (DELETE) the viewer's upvote on the target. */
export function setReaction(
  target: CommunityTarget,
  upvoted: boolean,
): Promise<ReactionState> {
  return communityRequest<ReactionState>(reactionPath(target), {
    method: upvoted ? "PUT" : "DELETE",
  });
}

export function setFavoriteTeam(
  teamId: number | null,
): Promise<CurrentUser> {
  return communityRequest<CurrentUser>("/api/v1/me/favorite-team", {
    method: "PUT",
    body: JSON.stringify({ teamId }),
  });
}

/** Sets the signed-in user's display name. */
export function setDisplayName(name: string): Promise<CurrentUser> {
  return communityRequest<CurrentUser>("/api/v1/me/display-name", {
    method: "PUT",
    body: JSON.stringify({ name }),
  });
}

/**
 * Stores the hidden suffix that generates the signed-in user's Animal Avatar.
 * `null` resets them to their Google profile picture.
 */
export function setAvatarSeed(avatarSeed: string | null): Promise<CurrentUser> {
  return communityRequest<CurrentUser>("/api/v1/me/avatar-seed", {
    method: "PUT",
    body: JSON.stringify({ avatarSeed }),
  });
}

export type Team = components["schemas"]["Team"];

export function listTeams(): Promise<Team[]> {
  return communityRequest<Team[]>("/api/v1/teams");
}

/** Reads one page of posts through the browser's same-origin rewrite. */
export function listPostsPage({
  limit = 20,
  offset = 0,
}: { limit?: number; offset?: number } = {}): Promise<PostPage> {
  const params = new URLSearchParams({ limit: String(limit), offset: String(offset) });
  return communityRequest<PostPage>(`/api/v1/posts?${params}`);
}

/** Publishes a post. Requires a session. */
export function createPost(body: CreatePostRequest): Promise<Post> {
  return communityRequest<Post>("/api/v1/posts", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

/** Deletes one of the signed-in user's own posts. */
export function deletePost(postId: number): Promise<void> {
  return communityRequest<void>(`/api/v1/posts/${postId}`, { method: "DELETE" });
}

/** Uploads a cover image and returns its delivery URL. */
export async function uploadImage(file: File): Promise<UploadImageResponse> {
  const form = new FormData();
  form.append("file", file);
  const response = await fetch("/api/v1/me/images", {
    method: "POST",
    body: form,
    cache: "no-store",
    credentials: "same-origin",
  });
  if (!response.ok) {
    let message = `Request failed (${response.status})`;
    let code: string | undefined;
    try {
      const body = (await response.json()) as ErrorResponse;
      if (body.message) message = body.message;
      code = body.code;
    } catch {
      // ignore
    }
    throw new CommunityApiError(message, response.status, code);
  }
  return (await response.json()) as UploadImageResponse;
}
