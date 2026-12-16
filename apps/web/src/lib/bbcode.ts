/**
 * The shared BBCode module for Community posts. Pure functions only: no React,
 * no network, no DOM. The composer preview and the post detail page both use
 * this module, and its word-count rule and embed allowlists mirror the Go
 * `internal/posts` core.
 */

export const MAX_WORDS = 600;
export const MAX_BODY_CHARS = 8000;
export const WORDS_PER_MINUTE = 200;

const THAI_BLOCK = /[\u0E00-\u0E7F]/;
const THAI_BASE_CHAR = /[\u0E01-\u0E30\u0E32-\u0E33\u0E40-\u0E46\u0E4F-\u0E5B]/;
const WORD_CHAR = /[\p{L}\p{N}]/u;

export function escapeHtml(input: string): string {
  return input
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function decodeEntities(raw: string): string {
  return raw
    .replace(/&amp;/g, "&")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">");
}

/**
 * Returns a safe absolute http(s) URL, or null. Quotes and angle brackets are
 * rejected so a URL can never break out of an attribute.
 */
export function safeUrl(raw: string): string | null {
  const url = decodeEntities(raw).trim();
  if (!/^https?:\/\/[^\s]+$/i.test(url)) return null;
  if (/["'<>`]/.test(url)) return null;
  try {
    const parsed = new URL(url);
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") return null;
  } catch {
    return null;
  }
  return url;
}

function hostOf(url: string): string | null {
  try {
    return new URL(url).hostname.toLowerCase().replace(/^www\./, "");
  } catch {
    return null;
  }
}

/** Extracts a YouTube video id from watch/shorts/embed/youtu.be URLs or a bare id. */
export function youtubeId(raw: string): string | null {
  const input = decodeEntities(raw).trim();
  if (/^[A-Za-z0-9_-]{11}$/.test(input)) return input;
  const url = safeUrl(input);
  if (!url) return null;
  const host = hostOf(url);
  if (host === "youtu.be") {
    const id = new URL(url).pathname.split("/").filter(Boolean)[0];
    return id && /^[A-Za-z0-9_-]{11}$/.test(id) ? id : null;
  }
  if (host === "youtube.com" || host === "m.youtube.com") {
    const parsed = new URL(url);
    if (parsed.pathname === "/watch") {
      const id = parsed.searchParams.get("v");
      return id && /^[A-Za-z0-9_-]{11}$/.test(id) ? id : null;
    }
    const match = parsed.pathname.match(/^\/(shorts|embed)\/([A-Za-z0-9_-]{11})/);
    return match ? match[2] : null;
  }
  return null;
}

/** Extracts the numeric video id from a full TikTok video URL. Short links fail. */
export function tiktokId(raw: string): string | null {
  const url = safeUrl(raw);
  if (!url) return null;
  const host = hostOf(url);
  if (host !== "tiktok.com" && host !== "m.tiktok.com") return null;
  const match = new URL(url).pathname.match(/\/video\/(\d+)/);
  return match ? match[1] : null;
}

/**
 * Returns the canonical Facebook Reel URL from a full Reel URL
 * (/reel/<id> or /<page>/videos/<id>). Short links and other paths fail.
 */
export function facebookReelCanonical(raw: string): string | null {
  const url = safeUrl(raw);
  if (!url) return null;
  const host = hostOf(url);
  if (host !== "facebook.com" && host !== "m.facebook.com") return null;
  const parsed = new URL(url);
  const reel = parsed.pathname.match(/^\/reel\/([A-Za-z0-9_-]+)/);
  if (reel) return `https://www.facebook.com/reel/${reel[1]}`;
  const video = parsed.pathname.match(/^\/([^/]+)\/videos\/([A-Za-z0-9_-]+)/);
  if (video) return `https://www.facebook.com/${video[1]}/videos/${video[2]}`;
  return null;
}

/** True when the URL points at a known short-link host (never followed). */
export function isShortVideoLink(raw: string): boolean {
  const url = safeUrl(raw);
  if (!url) return false;
  const host = new URL(url).hostname.toLowerCase();
  return host === "vt.tiktok.com" || host === "vm.tiktok.com" || host === "fb.watch";
}

function videoEmbedHtml(
  match: string,
  kind: "youtube" | "tiktok" | "reel",
  rawUrl: string,
): string {
  if (kind === "youtube") {
    const id = youtubeId(rawUrl);
    if (!id) return match;
    return `<div class="my-3 overflow-hidden rounded-lg border border-slate-200"><iframe src="https://www.youtube.com/embed/${id}" class="aspect-video w-full" title="YouTube video" allow="accelerometer; encrypted-media; picture-in-picture; fullscreen" allowfullscreen></iframe></div>`;
  }
  if (kind === "tiktok") {
    const id = tiktokId(rawUrl);
    if (!id) return match;
    return `<div class="my-3 flex justify-center"><iframe src="https://www.tiktok.com/embed/v2/${id}" class="h-[32rem] w-full max-w-sm rounded-lg border border-slate-200" title="TikTok video" allow="encrypted-media; fullscreen" allowfullscreen></iframe></div>`;
  }
  const canonical = facebookReelCanonical(rawUrl);
  if (!canonical) return match;
  const href = encodeURIComponent(canonical);
  return `<div class="my-3 flex justify-center"><iframe src="https://www.facebook.com/plugins/video.php?href=${href}&show_text=false" class="h-[32rem] w-full max-w-sm rounded-lg border border-slate-200" title="Facebook reel" allow="encrypted-media; fullscreen" allowfullscreen></iframe></div>`;
}

/** Removes BBCode tags, replacing each with a space so words do not merge. */
export function stripBbcode(source: string): string {
  return source.replace(/\[[^\]]*\]/g, " ");
}

/** True when the body contains at least one video embed tag. */
export function hasVideoEmbed(source: string): boolean {
  return /\[(youtube|tiktok|reel)\][^\[\]]+\[\/\1\]/i.test(source);
}

/**
 * The shared word-count rule: whitespace tokens with at least one non-Thai
 * letter or digit count as one word each; Thai base characters count as
 * words at ceil(count / 4).
 */
export function countWords(source: string): number {
  const text = stripBbcode(source);
  let latinTokens = 0;
  let thaiBase = 0;

  for (const token of text.split(/\s+/).filter(Boolean)) {
    let hasNonThaiWord = false;
    for (const ch of token) {
      if (THAI_BASE_CHAR.test(ch)) {
        thaiBase += 1;
        continue;
      }
      if (THAI_BLOCK.test(ch)) {
        continue;
      }
      if (WORD_CHAR.test(ch)) {
        hasNonThaiWord = true;
      }
    }
    if (hasNonThaiWord) {
      latinTokens += 1;
    }
  }

  return latinTokens + Math.ceil(thaiBase / 4);
}

export function readingMinutes(words: number): number {
  if (words <= 0) return 0;
  return Math.max(1, Math.ceil(words / WORDS_PER_MINUTE));
}

/** Returns safe HTML for a raw BBCode body. Escapes all text first. */
export function renderBbcode(source: string): string {
  let html = escapeHtml(source);

  // [img]url[/img] — only absolute http(s) URLs render.
  html = html.replace(/\[img\]([^[\]]+)\[\/img\]/gi, (match, url: string) => {
    const clean = safeUrl(url);
    if (!clean) return match;
    return `<img src="${escapeHtml(clean)}" alt="Attached image" referrerpolicy="no-referrer" loading="lazy" class="my-2 max-h-72 rounded-lg border border-slate-200" />`;
  });

  // [url=url]label[/url]
  html = html.replace(
    /\[url=([^[\]]+)\](.*?)\[\/url\]/gi,
    (match, url: string, label: string) => {
      const clean = safeUrl(url);
      if (!clean) return match;
      const text = label.trim() || escapeHtml(clean);
      return `<a href="${escapeHtml(clean)}" target="_blank" rel="noopener noreferrer nofollow" class="font-medium text-emerald-800 underline underline-offset-2">${text}</a>`;
    },
  );

  // [url]url[/url]
  html = html.replace(/\[url\]([^[\]]+)\[\/url\]/gi, (match, url: string) => {
    const clean = safeUrl(url);
    if (!clean) return match;
    return `<a href="${escapeHtml(clean)}" target="_blank" rel="noopener noreferrer nofollow" class="font-medium text-emerald-800 underline underline-offset-2">${escapeHtml(clean)}</a>`;
  });

  // Social video embeds: [youtube]…[/youtube], [tiktok]…[/tiktok], [reel]…[/reel]
  html = html.replace(/\[youtube\]([^[\]]+)\[\/youtube\]/gi, (match, url: string) =>
    videoEmbedHtml(match, "youtube", url),
  );
  html = html.replace(/\[tiktok\]([^[\]]+)\[\/tiktok\]/gi, (match, url: string) =>
    videoEmbedHtml(match, "tiktok", url),
  );
  html = html.replace(/\[reel\]([^[\]]+)\[\/reel\]/gi, (match, url: string) =>
    videoEmbedHtml(match, "reel", url),
  );

  html = html
    .replace(/\[b\](.*?)\[\/b\]/gis, "<strong>$1</strong>")
    .replace(/\[i\](.*?)\[\/i\]/gis, "<em>$1</em>")
    .replace(/\[u\](.*?)\[\/u\]/gis, "<u>$1</u>")
    .replace(
      /\[quote\](.*?)\[\/quote\]/gis,
      '<blockquote class="my-2 border-l-4 border-slate-300 pl-3 text-slate-600">$1</blockquote>',
    );

  // Paragraphs: split on blank lines.
  return html
    .split(/\n{2,}/)
    .map((chunk) => `<p class="mb-3 last:mb-0">${chunk.replace(/\n/g, "<br />")}</p>`)
    .join("");
}

export interface SelectionResult {
  value: string;
  start: number;
  end: number;
}

/** Wraps the current selection with before/after tags (or inserts a placeholder). */
export function wrapSelection(
  value: string,
  start: number,
  end: number,
  before: string,
  after: string,
  placeholder: string,
): SelectionResult {
  const selected = value.slice(start, end) || placeholder;
  const next = value.slice(0, start) + before + selected + after + value.slice(end);
  const selStart = start + before.length;
  const selEnd = selStart + selected.length;
  return { value: next, start: selStart, end: selEnd };
}

/** Inserts a block snippet at the caret, adding blank lines around it. */
export function insertBlock(
  value: string,
  start: number,
  end: number,
  snippet: string,
): SelectionResult {
  const lead = start > 0 && value[start - 1] !== "\n" ? "\n\n" : "";
  const trail = end < value.length && value[end] !== "\n" ? "\n\n" : "";
  const next = value.slice(0, start) + lead + snippet + trail + value.slice(end);
  const caret = start + lead.length + snippet.length;
  return { value: next, start: caret, end: caret };
}
