import type { components } from "./schema";

export type Article = components["schemas"]["Article"];
export type Source = components["schemas"]["Source"];
export type ArticlePage = components["schemas"]["ArticleListResponse"];
export type Competition = components["schemas"]["Competition"];
export type Team = components["schemas"]["Team"];
export type Match = components["schemas"]["Match"];
export type MatchStatus = components["schemas"]["MatchStatus"];
export type MatchPage = components["schemas"]["MatchListResponse"];
export type Post = components["schemas"]["Post"];
export type PostPage = components["schemas"]["PostListResponse"];

/** How stale the feed may be, in seconds. Matches the slice's ISR window. */
export const REVALIDATE_SECONDS = 60;

/** Page size the feed asks for; the API caps it at 100. */
export const FEED_PAGE_SIZE = 20;

/** Page size the Match Center asks for; the API caps it at 100. */
export const MATCH_PAGE_SIZE = 20;

/** Page size the Community list asks for; the API caps posts at 50. */
export const POST_PAGE_SIZE = 20;

const apiBase = () => process.env.API_INTERNAL_URL || "http://localhost:8080";

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

type QueryValue = string | number | readonly string[] | undefined;

function buildUrl(path: string, params: Record<string, QueryValue> = {}) {
  const url = new URL(path, apiBase());
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined) {
      continue;
    }
    if (Array.isArray(value)) {
      for (const item of value) {
        url.searchParams.append(key, item);
      }
      continue;
    }
    url.searchParams.set(key, String(value));
  }
  return url;
}

async function request<T>(path: string, params: Record<string, QueryValue> = {}): Promise<T> {
  const response = await fetch(buildUrl(path, params), {
    next: { revalidate: REVALIDATE_SECONDS },
  });

  if (!response.ok) {
    throw new ApiError(`request to ${path} failed`, response.status);
  }

  return (await response.json()) as T;
}

export interface ArticleQuery {
  leagues?: string[];
  sources?: string[];
  limit?: number;
  offset?: number;
}

/** Reads one page of the feed, newest first. */
export function listArticles({
  leagues = [],
  sources = [],
  limit = FEED_PAGE_SIZE,
  offset = 0,
}: ArticleQuery = {}): Promise<ArticlePage> {
  return request<ArticlePage>("/api/v1/articles", {
    league: leagues,
    source: sources,
    limit,
    offset,
  });
}

/** Reads one story, or null when no story has that slug. */
export async function getArticle(slug: string): Promise<Article | null> {
  const response = await fetch(buildUrl(`/api/v1/articles/${encodeURIComponent(slug)}`), {
    next: { revalidate: REVALIDATE_SECONDS },
  });

  if (response.status === 404) {
    return null;
  }
  if (!response.ok) {
    throw new ApiError("request for the story failed", response.status);
  }

  return (await response.json()) as Article;
}

/** Reads every configured outlet, the outlet filter's vocabulary. */
export function listSources(): Promise<Source[]> {
  return request<Source[]>("/api/v1/sources");
}

export interface MatchQuery {
  competition?: string;
  from?: string;
  to?: string;
  status?: MatchStatus;
  limit?: number;
  offset?: number;
}

/** Reads one page of fixtures ordered by kick-off, within the given window. */
export function listMatches({
  competition,
  from,
  to,
  status,
  limit = MATCH_PAGE_SIZE,
  offset = 0,
}: MatchQuery = {}): Promise<MatchPage> {
  return request<MatchPage>("/api/v1/matches", {
    competition,
    from,
    to,
    status,
    limit,
    offset,
  });
}

/** Reads one match, or null when no match has that ID. */
export async function getMatch(id: number): Promise<Match | null> {
  const response = await fetch(buildUrl(`/api/v1/matches/${id}`), {
    next: { revalidate: REVALIDATE_SECONDS },
  });

  if (response.status === 404) {
    return null;
  }
  if (!response.ok) {
    throw new ApiError("request for the match failed", response.status);
  }

  return (await response.json()) as Match;
}

/** Reads every stored competition, the Match Center filter's vocabulary. */
export function listCompetitions(): Promise<Competition[]> {
  return request<Competition[]>("/api/v1/competitions");
}

/**
 * Reads one page of Community posts, newest first. Community pages render
 * per request, so this fetch opts out of the ISR cache (`no-store`).
 */
export function listPosts({
  limit = POST_PAGE_SIZE,
  offset = 0,
}: { limit?: number; offset?: number } = {}): Promise<PostPage> {
  return requestNoStore<PostPage>("/api/v1/posts", { limit, offset });
}

/** Reads one Community post by slug, or null when no post has that slug. */
export async function getPost(slug: string): Promise<Post | null> {
  const response = await fetch(buildUrl(`/api/v1/posts/${encodeURIComponent(slug)}`), {
    cache: "no-store",
  });
  if (response.status === 404) {
    return null;
  }
  if (!response.ok) {
    throw new ApiError("request for the post failed", response.status);
  }
  return (await response.json()) as Post;
}

async function requestNoStore<T>(path: string, params: Record<string, QueryValue> = {}): Promise<T> {
  const response = await fetch(buildUrl(path, params), { cache: "no-store" });
  if (!response.ok) {
    throw new ApiError(`request to ${path} failed`, response.status);
  }
  return (await response.json()) as T;
}
