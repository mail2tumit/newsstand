/**
 * PROTOTYPE ONLY — small BBCode parser for the rich editor prototype.
 * Not production-grade. Escapes all HTML first, then turns a fixed set of
 * BBCode tags into safe markup.
 */

export const MAX_WORDS = 600;
export const WORDS_PER_MINUTE = 200;

export function escapeHtml(input: string): string {
  return input
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function safeUrl(raw: string): string | null {
  const url = raw.trim();
  if (!/^https?:\/\/[^\s]+$/i.test(url)) return null;
  return url;
}

function decodeEntities(raw: string): string {
  return raw.replace(/&amp;/g, "&").replace(/&quot;/g, '"').replace(/&#39;/g, "'");
}

function hostOf(url: string): string | null {
  try {
    return new URL(url).hostname.toLowerCase().replace(/^www\./, "");
  } catch {
    return null;
  }
}

/** Extracts a YouTube video id from watch/shorts/youtu.be/embed URLs or a bare id. */
function youtubeId(raw: string): string | null {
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

/** Extracts the numeric video id from a TikTok video URL. */
function tiktokId(raw: string): string | null {
  const url = safeUrl(decodeEntities(raw).trim());
  if (!url) return null;
  const host = hostOf(url);
  if (host !== "tiktok.com" && host !== "vt.tiktok.com" && host !== "m.tiktok.com") {
    return null;
  }
  const match = new URL(url).pathname.match(/\/video\/(\d+)/);
  return match ? match[1] : null;
}

/** Accepts a public Facebook Reel URL (facebook.com/reel/… or fb.watch/…). */
function facebookReelUrl(raw: string): string | null {
  const url = safeUrl(decodeEntities(raw).trim());
  if (!url) return null;
  const host = hostOf(url);
  if (host !== "facebook.com" && host !== "m.facebook.com" && host !== "fb.watch") {
    return null;
  }
  return url;
}

function videoEmbedHtml(match: string, kind: "youtube" | "tiktok" | "reel", rawUrl: string): string {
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
  const reel = facebookReelUrl(rawUrl);
  if (!reel) return match;
  const href = encodeURIComponent(reel);
  return `<div class="my-3 flex justify-center"><iframe src="https://www.facebook.com/plugins/video.php?href=${href}&show_text=false" class="h-[32rem] w-full max-w-sm rounded-lg border border-slate-200" title="Facebook reel" allow="encrypted-media; fullscreen" allowfullscreen></iframe></div>`;
}

export function stripBbcode(source: string): string {
  return source.replace(/\[[^\]]*\]/g, " ");
}

export function countWords(source: string): number {
  const text = stripBbcode(source).trim();
  if (!text) return 0;
  return text.split(/\s+/).filter(Boolean).length;
}

export function readingMinutes(words: number): number {
  if (words === 0) return 0;
  return Math.max(1, Math.ceil(words / WORDS_PER_MINUTE));
}

/** Returns safe HTML for preview. Expects raw BBCode from the user. */
export function renderBbcode(source: string): string {
  let html = escapeHtml(source);

  // [img]url[/img] — only http(s) URLs render.
  html = html.replace(/\[img\]([^\[\]]+)\[\/img\]/gi, (match, url: string) => {
    const clean = safeUrl(url);
    if (!clean) return match;
    return `<img src="${clean}" alt="Attached image" class="my-2 max-h-72 rounded-lg border border-slate-200" />`;
  });

  // [url=url]label[/url]
  html = html.replace(
    /\[url=([^\[\]]+)\](.*?)\[\/url\]/gi,
    (match, url: string, label: string) => {
      const clean = safeUrl(url);
      if (!clean) return match;
      const text = label.trim() || clean;
      return `<a href="${clean}" target="_blank" rel="noopener noreferrer nofollow" class="font-medium text-emerald-800 underline underline-offset-2">${text}</a>`;
    },
  );

  // [url]url[/url]
  html = html.replace(/\[url\]([^\[\]]+)\[\/url\]/gi, (match, url: string) => {
    const clean = safeUrl(url);
    if (!clean) return match;
    return `<a href="${clean}" target="_blank" rel="noopener noreferrer nofollow" class="font-medium text-emerald-800 underline underline-offset-2">${clean}</a>`;
  });

  // Social video embeds: [youtube]…[/youtube], [tiktok]…[/tiktok], [reel]…[/reel]
  html = html.replace(/\[youtube\]([^\[\]]+)\[\/youtube\]/gi, (match, url: string) =>
    videoEmbedHtml(match, "youtube", url),
  );
  html = html.replace(/\[tiktok\]([^\[\]]+)\[\/tiktok\]/gi, (match, url: string) =>
    videoEmbedHtml(match, "tiktok", url),
  );
  html = html.replace(/\[reel\]([^\[\]]+)\[\/reel\]/gi, (match, url: string) =>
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
