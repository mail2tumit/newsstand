import type { components } from "./schema";

export type Article = components["schemas"]["Article"];
export type Source = components["schemas"]["Source"];
export type ArticlePage = components["schemas"]["ArticleListResponse"];

/** How stale the feed may be, in seconds. Matches the slice's ISR window. */
export const REVALIDATE_SECONDS = 60;

/** Page size the feed asks for; the API caps it at 100. */
export const FEED_PAGE_SIZE = 20;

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
