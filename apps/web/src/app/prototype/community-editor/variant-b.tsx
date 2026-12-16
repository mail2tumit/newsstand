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
 * Variant B — "Split view".
 * Two panes side by side: source editor on the left, live rendered post on
 * the right. Mobile shows a Source/Preview tab switch instead.
 */
export const VARIANT_B_NAME = "Split editor + live preview";

const INITIAL = `The [b]false nine[/b] worked because the opposing pivot kept stepping out of the gap.

Next week the pivot stays home, and the same pass goes [i]nowhere[/i].

More on the setup: [url=https://example.com/tactics]tactics breakdown[/url]`;

export function VariantB() {
  const [value, setValue] = useState(INITIAL);
  const [mobileTab, setMobileTab] = useState<"source" | "preview">("source");
  const areaRef = useRef<HTMLTextAreaElement>(null);

  const words = useMemo(() => countWords(value), [value]);
  const minutes = readingMinutes(words);
  const preview = useMemo(() => ({ __html: renderBbcode(value) }), [value]);

  function apply(result: SelectionResult) {
    setValue(result.value);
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
  function block(snippet: string) {
    const el = areaRef.current;
    if (!el) return;
    apply(insertBlock(value, el.selectionStart, el.selectionEnd, snippet));
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-6xl flex-col gap-5 px-4 py-10 pb-24 sm:px-6">
      <div className="rounded-md border border-dashed border-amber-400 bg-amber-50 px-3 py-2 text-xs text-amber-900">
        PROTOTYPE — mock data only. Variant B: {VARIANT_B_NAME}
      </div>

      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Write a post</h1>
          <p className="mt-1 text-sm text-slate-600">
            BBCode source on the left, rendered post on the right.
          </p>
        </div>
        <div className="flex gap-1 rounded-lg bg-slate-100 p-1 text-xs font-medium lg:hidden">
          <button
            type="button"
            onClick={() => setMobileTab("source")}
            className={`rounded-md px-3 py-1.5 ${mobileTab === "source" ? "bg-white text-slate-900 shadow-sm" : "text-slate-600"}`}
          >
            Source
          </button>
          <button
            type="button"
            onClick={() => setMobileTab("preview")}
            className={`rounded-md px-3 py-1.5 ${mobileTab === "preview" ? "bg-white text-slate-900 shadow-sm" : "text-slate-600"}`}
          >
            Preview
          </button>
        </div>
      </header>

      <div className="grid gap-5 lg:grid-cols-2">
        <section
          className={`${mobileTab === "preview" ? "hidden" : "flex"} flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm lg:flex`}
        >
          <div className="flex flex-wrap items-center gap-1 border-b border-slate-200 bg-slate-50 px-3 py-2">
            <button type="button" onClick={() => wrap("[b]", "[/b]", "bold text")} className="rounded-md px-2 py-1 text-sm font-bold text-slate-700 hover:bg-slate-200">
              B
            </button>
            <button type="button" onClick={() => wrap("[i]", "[/i]", "italic text")} className="rounded-md px-2 py-1 text-sm italic text-slate-700 hover:bg-slate-200">
              I
            </button>
            <button type="button" onClick={() => wrap("[u]", "[/u]", "underlined text")} className="rounded-md px-2 py-1 text-sm underline text-slate-700 hover:bg-slate-200">
              U
            </button>
            <span className="mx-1 w-px bg-slate-300" aria-hidden="true" />
            <button type="button" onClick={() => wrap("[url=https://example.com]", "[/url]", "link text")} className="rounded-md px-2 py-1 text-sm font-medium text-emerald-800 hover:bg-slate-200">
              Link
            </button>
            <button type="button" onClick={() => block("[img]https://example.com/image.jpg[/img]")} className="rounded-md px-2 py-1 text-sm font-medium text-emerald-800 hover:bg-slate-200">
              Image
            </button>
            <button type="button" onClick={() => block("[quote]Quote from another post[/quote]")} className="rounded-md px-2 py-1 text-sm font-medium text-slate-700 hover:bg-slate-200">
              Quote
            </button>
            <span className="mx-1 w-px bg-slate-300" aria-hidden="true" />
            <button type="button" onClick={() => block("[youtube]https://www.youtube.com/shorts/VIDEO_ID[/youtube]")} className="rounded-md px-2 py-1 text-sm font-medium text-red-700 hover:bg-slate-200">
              YouTube
            </button>
            <button type="button" onClick={() => block("[tiktok]https://www.tiktok.com/@user/video/VIDEO_ID[/tiktok]")} className="rounded-md px-2 py-1 text-sm font-medium text-slate-800 hover:bg-slate-200">
              TikTok
            </button>
            <button type="button" onClick={() => block("[reel]https://www.facebook.com/reel/REEL_ID[/reel]")} className="rounded-md px-2 py-1 text-sm font-medium text-blue-700 hover:bg-slate-200">
              Reel
            </button>
          </div>
          <textarea
            ref={areaRef}
            value={value}
            onChange={(e) => setValue(e.target.value)}
            rows={16}
            className="w-full flex-1 resize-none px-4 py-3 font-mono text-sm leading-relaxed text-slate-800 focus:outline-none"
            aria-label="Post body in BBCode"
          />
          <div className="flex items-center justify-between border-t border-slate-200 px-4 py-2 text-xs text-slate-500">
            <span className={words > MAX_WORDS ? "font-semibold text-red-600" : ""}>
              {words} / {MAX_WORDS} words
            </span>
            <span>About {minutes || 1} min read</span>
          </div>
        </section>

        <section
          className={`${mobileTab === "source" ? "hidden" : "flex"} flex-col rounded-xl border border-slate-200 bg-white shadow-sm lg:flex`}
          aria-label="Preview"
        >
          <div className="border-b border-slate-200 bg-slate-50 px-4 py-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
            Preview
          </div>
          <div
            className="flex-1 px-5 py-4 text-sm leading-relaxed text-slate-800"
            dangerouslySetInnerHTML={preview}
          />
        </section>
      </div>
    </main>
  );
}
