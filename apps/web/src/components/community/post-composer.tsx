"use client";

import { useMutation } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";

import { createPost, uploadImage, type CurrentUser } from "@/lib/api/community";
import {
  MAX_WORDS,
  countWords,
  hasVideoEmbed,
  insertBlock,
  readingMinutes,
  renderBbcode,
  wrapSelection,
  type SelectionResult,
} from "@/lib/bbcode";
import { CommunityScope } from "./community-scope";
import { MutationError, SignInPrompt } from "./mutation-error";
import { useCurrentUser } from "./use-current-user";

const RETURN_TO = "/community/new";
const MAX_IMAGE_BYTES = 10 * 1024 * 1024;

function ComposerForm({ user }: { user: CurrentUser }) {
  const router = useRouter();
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [referenceUrl, setReferenceUrl] = useState("");
  const [imageUrl, setImageUrl] = useState("");
  const [uploadedUrl, setUploadedUrl] = useState<string | null>(null);
  const [uploadError, setUploadError] = useState<string | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  useEffect(() => {
    return () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl);
    };
  }, [previewUrl]);
  const upload = useMutation({
    mutationFn: (file: File) => uploadImage(file),
    onSuccess: (res) => {
      setImageUrl(res.url);
      setUploadedUrl(res.url);
      setUploadError(null);
    },
    onError: (err) => {
      setPreviewUrl(null);
      setUploadError(err instanceof Error ? err.message : "Upload failed.");
    },
  });
  const [mobileTab, setMobileTab] = useState<"source" | "preview">("source");
  const [localError, setLocalError] = useState<string | null>(null);
  const areaRef = useRef<HTMLTextAreaElement>(null);

  const words = useMemo(() => countWords(body), [body]);
  const minutes = readingMinutes(words);
  const overLimit = words > MAX_WORDS;
  const preview = useMemo(() => ({ __html: renderBbcode(body) }), [body]);
  const create = useMutation({ mutationFn: createPost });

  function apply(result: SelectionResult) {
    setBody(result.value);
    requestAnimationFrame(() => {
      areaRef.current?.focus();
      areaRef.current?.setSelectionRange(result.start, result.end);
    });
  }

  function wrap(before: string, after: string, placeholder: string) {
    const el = areaRef.current;
    if (!el) return;
    apply(wrapSelection(body, el.selectionStart, el.selectionEnd, before, after, placeholder));
  }

  function block(snippet: string) {
    const el = areaRef.current;
    if (!el) return;
    apply(insertBlock(body, el.selectionStart, el.selectionEnd, snippet));
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    if (!title.trim()) {
      setLocalError("Add a title first.");
      return;
    }
    if (!body.trim()) {
      setLocalError("Write something first.");
      return;
    }
    if (overLimit) {
      setLocalError(`Trim the post to ${MAX_WORDS} words or fewer before publishing.`);
      return;
    }
    setLocalError(null);
    create.mutate(
      {
        title: title.trim(),
        body: body.trim(),
        referenceUrl: referenceUrl.trim() || null,
        imageUrl: imageUrl.trim() || null,
      },
      {
        onSuccess: (post) => {
          router.push(`/community/${post.slug}`);
        },
      },
    );
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-5">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Write a post</h1>
          <p className="mt-1 text-sm text-slate-600">
            BBCode source on the left, rendered post on the right. Publishing as {user.name}.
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

      <div className="space-y-3 rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
        <label className="block">
          <span className="text-sm font-medium text-slate-700">Title</span>
          <input
            type="text"
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            maxLength={200}
            placeholder="A short, clear title"
            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-emerald-800 focus:outline-none focus:ring-1 focus:ring-emerald-800"
          />
        </label>
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="block">
            <span className="text-sm font-medium text-slate-700">Reference link (optional)</span>
            <input
              type="url"
              value={referenceUrl}
              onChange={(event) => setReferenceUrl(event.target.value)}
              placeholder="https://…"
              className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-emerald-800 focus:outline-none focus:ring-1 focus:ring-emerald-800"
            />
          </label>
          <div className="block">
            <label htmlFor="cover-image-file" className="text-sm font-medium text-slate-700">
              Cover image (optional)
            </label>
            <div className="mt-1 flex flex-col gap-2">
              <input
                id="cover-image-file"
                type="file"
                accept="image/jpeg,image/png,image/webp,image/gif"
                disabled={upload.isPending}
                onChange={(event) => {
                  const input = event.currentTarget;
                  const file = input.files?.[0];
                  if (!file) return;
                  // Reset so picking the same file again fires onChange (for retries).
                  input.value = "";
                  if (uploadedUrl && imageUrl === uploadedUrl) {
                    setImageUrl("");
                  }
                  setUploadedUrl(null);
                  if (file.size > MAX_IMAGE_BYTES) {
                    setPreviewUrl(null);
                    setUploadError("Image must be 10 MB or smaller.");
                    return;
                  }
                  setUploadError(null);
                  setPreviewUrl(URL.createObjectURL(file));
                  upload.mutate(file);
                }}
                className="w-full text-sm text-slate-700 file:mr-3 file:rounded-md file:border-0 file:bg-emerald-50 file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-emerald-800 hover:file:bg-emerald-100"
              />
              {upload.isPending ? (
                <p className="text-xs text-slate-500">Uploading…</p>
              ) : null}
              {uploadError ? (
                <p role="alert" className="text-xs text-red-700">{uploadError}</p>
              ) : null}
              {previewUrl ? (
                // eslint-disable-next-line @next/next/no-img-element
                <img src={previewUrl} alt="Cover preview" className="h-24 w-auto rounded-md border border-slate-200 object-cover" />
              ) : null}
              <input
                type="url"
                aria-label="Cover image URL"
                value={imageUrl}
                onChange={(event) => setImageUrl(event.target.value)}
                placeholder="or paste an image URL"
                className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-emerald-800 focus:outline-none focus:ring-1 focus:ring-emerald-800"
              />
            </div>
          </div>
        </div>
      </div>

      <div className="grid gap-5 lg:grid-cols-2">
        <section
          className={`${mobileTab === "preview" ? "hidden" : "flex"} flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm lg:flex`}
        >
          <div className="flex flex-wrap items-center gap-1 border-b border-slate-200 bg-slate-50 px-3 py-2">
            <button type="button" onClick={() => wrap("[b]", "[/b]", "bold text")} aria-label="Bold" className="rounded-md px-2 py-1 text-sm font-bold text-slate-700 hover:bg-slate-200">
              B
            </button>
            <button type="button" onClick={() => wrap("[i]", "[/i]", "italic text")} aria-label="Italic" className="rounded-md px-2 py-1 text-sm italic text-slate-700 hover:bg-slate-200">
              I
            </button>
            <button type="button" onClick={() => wrap("[u]", "[/u]", "underlined text")} aria-label="Underline" className="rounded-md px-2 py-1 text-sm underline text-slate-700 hover:bg-slate-200">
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
            <button type="button" onClick={() => block("[list][*]item[/list]")} aria-label="Bulleted list" className="rounded-md px-2 py-1 text-sm font-medium text-slate-700 hover:bg-slate-200">
              List
            </button>
            <button type="button" onClick={() => block("[list=1][*]item[/list]")} aria-label="Numbered list" className="rounded-md px-2 py-1 text-sm font-medium text-slate-700 hover:bg-slate-200">
              1.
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
            value={body}
            onChange={(event) => setBody(event.target.value)}
            rows={16}
            placeholder="Share your own take. Leave a blank line between paragraphs."
            className="w-full flex-1 resize-none px-4 py-3 font-mono text-sm leading-relaxed text-slate-800 placeholder:text-slate-400 focus:outline-none"
            aria-label="Post body in BBCode"
          />
          <div className="flex items-center justify-between gap-2 border-t border-slate-200 px-4 py-2 text-xs text-slate-500">
            <span className={overLimit ? "font-semibold text-red-600" : ""}>
              {words} / {MAX_WORDS} words
            </span>
            <span>About {minutes || 1} min read</span>
          </div>
          {overLimit ? (
            <p role="alert" className="border-t border-red-200 bg-red-50 px-4 py-2 text-xs text-red-700">
              Over the {MAX_WORDS}-word limit by {words - MAX_WORDS} words. Trim the post before publishing.
            </p>
          ) : null}
        </section>

        <section
          className={`${mobileTab === "source" ? "hidden" : "flex"} flex-col rounded-xl border border-slate-200 bg-white shadow-sm lg:flex`}
          aria-label="Preview"
        >
          <div className="border-b border-slate-200 bg-slate-50 px-4 py-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
            Preview
          </div>
          {title.trim() || body.trim() ? (
            <div className="flex-1 space-y-3 px-5 py-4">
              {title.trim() ? (
                <h2 className="text-2xl font-bold leading-tight tracking-tight text-slate-900">
                  {title.trim()}
                </h2>
              ) : null}
              <div
                className="text-sm leading-relaxed text-slate-800"
                dangerouslySetInnerHTML={preview}
              />
            </div>
          ) : (
            <p className="flex-1 px-5 py-4 text-sm text-slate-500">
              Start typing to see the rendered post.
            </p>
          )}
          {hasVideoEmbed(body) ? (
            <p className="border-t border-slate-100 px-5 py-2 text-xs text-slate-500">
              Video embeds load from YouTube, TikTok, or Facebook, which may set cookies.
            </p>
          ) : null}
        </section>
      </div>

      {localError ? (
        <p role="alert" className="text-sm text-red-700">{localError}</p>
      ) : (
        <MutationError error={create.error} returnTo={RETURN_TO} />
      )}
      <div className="flex flex-wrap items-center gap-3">
        <button
          type="submit"
          disabled={create.isPending || upload.isPending || overLimit}
          className="rounded-full bg-emerald-800 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-900 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {create.isPending ? "Publishing…" : "Publish post"}
        </button>
        <p className="text-xs text-slate-500">
          Body limit: {MAX_WORDS} words. Video tags accept full YouTube, TikTok, and Facebook Reel links only.
        </p>
      </div>
    </form>
  );
}

function PostComposerInner() {
  const userQuery = useCurrentUser();
  if (userQuery.isPending) {
    return <p className="text-sm text-slate-500">Loading…</p>;
  }
  if (!userQuery.data) {
    return (
      <div className="space-y-3 rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">Write a post</h1>
        <SignInPrompt returnTo={RETURN_TO} action="to write a post." />
      </div>
    );
  }
  return <ComposerForm user={userQuery.data} />;
}

/** The write-post composer, scoped so auth state is never cached by a page. */
export function PostComposer() {
  return (
    <CommunityScope>
      <PostComposerInner />
    </CommunityScope>
  );
}
