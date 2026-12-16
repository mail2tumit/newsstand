"use client";

import { useMemo, useRef, useState } from "react";

import {
  MAX_WORDS,
  countWords,
  readingMinutes,
  renderBbcode,
  wrapSelection,
  insertBlock,
  type SelectionResult,
} from "./bbcode";

/**
 * Variant C — "Tabbed editor with insert popovers".
 * GitHub-style Write / Preview tabs in a single pane. Link, image and quote
 * buttons open small inline popovers to fill in URL and label instead of
 * inserting a raw placeholder.
 */
export const VARIANT_C_NAME = "Tabbed editor + insert popovers";

const INITIAL = `Derby day from the Kop: the [b]ten minutes after the equaliser[/b] were louder than kick-off.

I kept the third paragraph of the [i]original piece[/i] as close to the source as I could.`;

type Popover = "link" | "image" | "quote" | "youtube" | "tiktok" | "reel" | null;

export function VariantC() {
  const [value, setValue] = useState(INITIAL);
  const [tab, setTab] = useState<"write" | "preview">("write");
  const [popover, setPopover] = useState<Popover>(null);
  const [linkUrl, setLinkUrl] = useState("https://");
  const [linkLabel, setLinkLabel] = useState("");
  const [imgUrl, setImgUrl] = useState("https://");
  const [quoteText, setQuoteText] = useState("");
  const [videoUrl, setVideoUrl] = useState("https://");
  const areaRef = useRef<HTMLTextAreaElement>(null);

  const words = useMemo(() => countWords(value), [value]);
  const minutes = readingMinutes(words);
  const preview = useMemo(() => ({ __html: renderBbcode(value) }), [value]);

  function apply(result: SelectionResult) {
    setValue(result.value);
    setPopover(null);
    setTab("write");
    requestAnimationFrame(() => {
      areaRef.current?.focus();
      areaRef.current?.setSelectionRange(result.start, result.end);
    });
  }
  function wrap(before: string, after: string, placeholder: string) {
    const el = areaRef.current;
    if (!el) return;
    apply(wrapSelection(value, el.selectionStart, el.selectionEnd, before, after, placeholder));
  }
  function insert(snippet: string) {
    const el = areaRef.current;
    const start = el?.selectionStart ?? value.length;
    const end = el?.selectionEnd ?? value.length;
    apply(insertBlock(value, start, end, snippet));
  }

  function confirmPopover() {
    if (popover === "link") {
      insert(`[url=${linkUrl.trim()}]${linkLabel.trim() || linkUrl.trim()}[/url]`);
      setLinkUrl("https://");
      setLinkLabel("");
    } else if (popover === "image") {
      insert(`[img]${imgUrl.trim()}[/img]`);
      setImgUrl("https://");
    } else if (popover === "quote") {
      insert(`[quote]${quoteText.trim() || "Quote from another post"}[/quote]`);
      setQuoteText("");
    } else if (popover) {
      const label = popover === "youtube" ? "youtube" : popover;
      insert(`[${label}]${videoUrl.trim()}[/${label}]`);
      setVideoUrl("https://");
    }
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-5 px-4 py-10 pb-24 sm:px-6">
      <div className="rounded-md border border-dashed border-amber-400 bg-amber-50 px-3 py-2 text-xs text-amber-900">
        PROTOTYPE — mock data only. Variant C: {VARIANT_C_NAME}
      </div>

      <header>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">Write a post</h1>
        <p className="mt-1 text-sm text-slate-600">
          Switch between Write and Preview. Toolbar buttons insert BBCode for you.
        </p>
      </header>

      <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
        <div className="flex items-center justify-between gap-2 border-b border-slate-200 bg-slate-50 px-3 py-2">
          <div className="flex gap-1 text-xs font-medium">
            <button
              type="button"
              onClick={() => setTab("write")}
              className={`rounded-md px-3 py-1.5 ${tab === "write" ? "bg-white text-slate-900 shadow-sm" : "text-slate-600"}`}
            >
              Write
            </button>
            <button
              type="button"
              onClick={() => setTab("preview")}
              className={`rounded-md px-3 py-1.5 ${tab === "preview" ? "bg-white text-slate-900 shadow-sm" : "text-slate-600"}`}
            >
              Preview
            </button>
          </div>
          <span className={`text-xs ${words > MAX_WORDS ? "font-semibold text-red-600" : "text-slate-500"}`}>
            {words} / {MAX_WORDS} words · {minutes || 1} min
          </span>
        </div>

        {tab === "write" ? (
          <>
            <div className="flex flex-wrap items-center gap-1 border-b border-slate-200 px-3 py-2">
              <button type="button" onClick={() => wrap("[b]", "[/b]", "bold text")} className="rounded-md px-2 py-1 text-sm font-bold text-slate-700 hover:bg-slate-100">
                B
              </button>
              <button type="button" onClick={() => wrap("[i]", "[/i]", "italic text")} className="rounded-md px-2 py-1 text-sm italic text-slate-700 hover:bg-slate-100">
                I
              </button>
              <button type="button" onClick={() => wrap("[u]", "[/u]", "underlined text")} className="rounded-md px-2 py-1 text-sm underline text-slate-700 hover:bg-slate-100">
                U
              </button>
              <span className="mx-1 w-px bg-slate-200" aria-hidden="true" />
              <button
                type="button"
                onClick={() => setPopover(popover === "link" ? null : "link")}
                className={`rounded-md px-2 py-1 text-sm font-medium hover:bg-slate-100 ${popover === "link" ? "bg-emerald-50 text-emerald-900" : "text-emerald-800"}`}
              >
                Link
              </button>
              <button
                type="button"
                onClick={() => setPopover(popover === "image" ? null : "image")}
                className={`rounded-md px-2 py-1 text-sm font-medium hover:bg-slate-100 ${popover === "image" ? "bg-emerald-50 text-emerald-900" : "text-emerald-800"}`}
              >
                Image
              </button>
              <button
                type="button"
                onClick={() => setPopover(popover === "quote" ? null : "quote")}
                className={`rounded-md px-2 py-1 text-sm font-medium hover:bg-slate-100 ${popover === "quote" ? "bg-emerald-50 text-emerald-900" : "text-slate-700"}`}
              >
                Quote
              </button>
              <span className="mx-1 w-px bg-slate-200" aria-hidden="true" />
              <button
                type="button"
                onClick={() => setPopover(popover === "youtube" ? null : "youtube")}
                className={`rounded-md px-2 py-1 text-sm font-medium hover:bg-slate-100 ${popover === "youtube" ? "bg-red-50 text-red-900" : "text-red-700"}`}
              >
                YouTube
              </button>
              <button
                type="button"
                onClick={() => setPopover(popover === "tiktok" ? null : "tiktok")}
                className={`rounded-md px-2 py-1 text-sm font-medium hover:bg-slate-100 ${popover === "tiktok" ? "bg-slate-200 text-slate-900" : "text-slate-800"}`}
              >
                TikTok
              </button>
              <button
                type="button"
                onClick={() => setPopover(popover === "reel" ? null : "reel")}
                className={`rounded-md px-2 py-1 text-sm font-medium hover:bg-slate-100 ${popover === "reel" ? "bg-blue-50 text-blue-900" : "text-blue-700"}`}
              >
                Reel
              </button>
            </div>

            {popover ? (
              <div className="space-y-2 border-b border-slate-200 bg-emerald-50/60 px-4 py-3 text-sm">
                {popover === "link" ? (
                  <div className="grid gap-2 sm:grid-cols-2">
                    <input
                      type="url"
                      value={linkUrl}
                      onChange={(e) => setLinkUrl(e.target.value)}
                      placeholder="https://example.com"
                      className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                    />
                    <input
                      type="text"
                      value={linkLabel}
                      onChange={(e) => setLinkLabel(e.target.value)}
                      placeholder="Link text (optional)"
                      className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                    />
                  </div>
                ) : null}
                {popover === "image" ? (
                  <input
                    type="url"
                    value={imgUrl}
                    onChange={(e) => setImgUrl(e.target.value)}
                    placeholder="https://example.com/image.jpg"
                    className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                  />
                ) : null}
                {popover === "quote" ? (
                  <input
                    type="text"
                    value={quoteText}
                    onChange={(e) => setQuoteText(e.target.value)}
                    placeholder="Quote from another post"
                    className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                  />
                ) : null}
                {popover === "youtube" ? (
                  <input
                    type="url"
                    value={videoUrl}
                    onChange={(e) => setVideoUrl(e.target.value)}
                    placeholder="https://www.youtube.com/shorts/…"
                    className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                  />
                ) : null}
                {popover === "tiktok" ? (
                  <input
                    type="url"
                    value={videoUrl}
                    onChange={(e) => setVideoUrl(e.target.value)}
                    placeholder="https://www.tiktok.com/@user/video/…"
                    className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                  />
                ) : null}
                {popover === "reel" ? (
                  <input
                    type="url"
                    value={videoUrl}
                    onChange={(e) => setVideoUrl(e.target.value)}
                    placeholder="https://www.facebook.com/reel/…"
                    className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                  />
                ) : null}
                <div className="flex justify-end gap-2">
                  <button
                    type="button"
                    onClick={() => setPopover(null)}
                    className="rounded-md px-3 py-1 text-xs font-medium text-slate-600 hover:bg-slate-200"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    onClick={confirmPopover}
                    className="rounded-md bg-emerald-800 px-3 py-1 text-xs font-semibold text-white"
                  >
                    Insert
                  </button>
                </div>
              </div>
            ) : null}

            <textarea
              ref={areaRef}
              value={value}
              onChange={(e) => setValue(e.target.value)}
              rows={13}
              className="block w-full resize-y px-4 py-3 font-mono text-sm leading-relaxed text-slate-800 focus:outline-none"
              aria-label="Post body in BBCode"
            />
          </>
        ) : (
          <div
            className="min-h-[18rem] px-5 py-4 text-sm leading-relaxed text-slate-800"
            dangerouslySetInnerHTML={preview}
          />
        )}
      </section>

      <section aria-label="BBCode cheat sheet" className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-xs text-slate-600">
        <h2 className="mb-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
          Supported BBCode
        </h2>
        <div className="grid gap-x-6 gap-y-1 sm:grid-cols-2">
          <code>[b]bold[/b]</code>
          <code>[i]italic[/i]</code>
          <code>[u]underline[/u]</code>
          <code>[quote]quoted text[/quote]</code>
          <code>[url=https://…]link text[/url]</code>
          <code>[img]https://…/image.jpg[/img]</code>
          <code>[youtube]https://www.youtube.com/shorts/…[/youtube]</code>
          <code>[tiktok]https://www.tiktok.com/@user/video/…[/tiktok]</code>
          <code>[reel]https://www.facebook.com/reel/…[/reel]</code>
        </div>
      </section>
    </main>
  );
}
