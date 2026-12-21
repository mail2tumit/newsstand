import type {
  CommunityComment,
  CommunityTarget,
  CurrentUser,
  CommentThreadResponse,
} from "@/lib/api/community";

export function threadQueryKey(target: CommunityTarget) {
  return ["community-thread", target.kind === "article" ? `article:${target.slug}` : `match:${target.id}`] as const;
}

export function optimisticComment(
  id: number,
  body: string,
  author: CurrentUser,
  parentId: number | null,
): CommunityComment {
  return {
    id,
    body,
    author: {
      id: author.id,
      name: author.name,
      avatarUrl: author.avatarUrl ?? null,
      avatarSeed: author.avatarSeed ?? null,
      favoriteTeam: author.favoriteTeam,
    },
    parentId,
    createdAt: new Date().toISOString(),
    editedAt: null,
    mine: true,
    replies: [],
  };
}

export function insertComment(
  thread: CommentThreadResponse,
  comment: CommunityComment,
): CommentThreadResponse {
  if (comment.parentId == null) {
    return { ...thread, comments: [...thread.comments, comment] };
  }
  return {
    ...thread,
    comments: thread.comments.map((c) =>
      c.id === comment.parentId ? { ...c, replies: [...c.replies, comment] } : c,
    ),
  };
}

export function updateCommentBody(
  thread: CommentThreadResponse,
  id: number,
  body: string,
): CommentThreadResponse {
  const mapOne = (c: CommunityComment): CommunityComment =>
    c.id === id
      ? { ...c, body, editedAt: new Date().toISOString() }
      : { ...c, replies: c.replies.map(mapOne) };
  return { ...thread, comments: thread.comments.map(mapOne) };
}

export function removeComment(
  thread: CommentThreadResponse,
  id: number,
): CommentThreadResponse {
  return {
    ...thread,
    comments: thread.comments
      .filter((c) => c.id !== id)
      .map((c) => ({ ...c, replies: c.replies.filter((r) => r.id !== id) })),
  };
}
