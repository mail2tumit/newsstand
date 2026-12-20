"use client";

import { useMemo, useState } from "react";

import { animalAvatarSvg } from "./animal-avatar";

/**
 * THROWAWAY UI PROTOTYPE (Variant A — chosen by the user).
 *
 * Question: how should a signed-in user choose an animal avatar and reset back
 * to their Google profile picture?
 *
 * Model under test (confirmed):
 * - display name = the name the user chooses (no new "username" concept);
 * - seed = display name + a hidden random suffix, stored separately;
 * - the suffix is never shown in the UI (only "stored separately" is reported);
 * - Random re-rolls the hidden suffix; Reset clears the animal avatar and
 *   returns to the Google profile picture.
 *
 * State is in-memory only: no DB/API, no persistence.
 */
const GOOGLE_PHOTO =
  "https://lh3.googleusercontent.com/a/ACg8ocK-demo-google-profile-photo=s96-c"; // mock Google profile picture

type AvatarSource = "google" | "animal";

/** Hidden on purpose: the user sees their display name, never this number. */
function randomHiddenSuffix(): string {
  return String(Math.floor(Math.random() * 900) + 100);
}

function seedFor(displayName: string, hiddenSuffix: string): string {
  return `${displayName.trim() || "avatar"}-${hiddenSuffix}`;
}

function Avatar({
  source,
  seed,
  size = 40,
  className = "",
}: {
  source: AvatarSource;
  seed: string;
  size?: number;
  className?: string;
}) {
  if (source === "animal") {
    const svg = animalAvatarSvg(seed, size);
    return (
      <span
        role="img"
        aria-label="Animal avatar"
        className={`inline-block overflow-hidden rounded-full bg-slate-100 ring-2 ring-emerald-700/20 ${className}`}
        style={{ width: size, height: size }}
        dangerouslySetInnerHTML={{ __html: svg }}
      />
    );
  }
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img
      src={GOOGLE_PHOTO}
      alt="Google profile picture"
      width={size}
      height={size}
      className={`inline-block rounded-full object-cover ring-2 ring-slate-200 ${className}`}
      referrerPolicy="no-referrer"
    />
  );
}

function SourceLabel({ source }: { source: AvatarSource }) {
  return source === "animal" ? (
    <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-800">
      <span className="h-1.5 w-1.5 rounded-full bg-emerald-600" /> Using animal avatar
    </span>
  ) : (
    <span className="inline-flex items-center gap-1 rounded-full bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-700">
      <span className="h-1.5 w-1.5 rounded-full bg-slate-500" /> Using Google profile picture
    </span>
  );
}

function NavPreview({ source, seed }: { source: AvatarSource; seed: string }) {
  return (
    <div className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm">
      <p className="mb-2 text-[10px] font-semibold uppercase tracking-[0.18em] text-slate-400">
        Live preview · nav / comment author
      </p>
      <div className="flex items-center justify-between gap-4">
        <div className="flex items-center gap-2 text-sm font-semibold text-slate-800">
          <span className="rounded bg-emerald-800 px-2 py-1 text-xs font-bold text-white">N</span>
          <span>Newsstand</span>
        </div>
        <div className="flex items-center gap-2">
          <Avatar source={source} seed={seed} size={28} />
          <span className="text-xs font-semibold text-slate-700">Alex Reader</span>
          <span className="rounded-full px-2 py-1 text-[11px] font-semibold text-slate-500 ring-1 ring-slate-200">
            Sign out
          </span>
        </div>
      </div>
      <div className="mt-3 flex items-center gap-2 border-t border-slate-100 pt-3">
        <Avatar source={source} seed={seed} size={24} />
        <span className="text-sm font-semibold text-slate-900">Alex Reader</span>
        <span className="rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-800">
          Favourite team: THA
        </span>
        <span className="text-xs text-slate-400">· just now</span>
      </div>
    </div>
  );
}

/** Surfaces the full relevant state — without ever printing the hidden number. */
function StatePanel({ source, displayName }: { source: AvatarSource; displayName: string }) {
  return (
    <div className="rounded-lg border border-dashed border-slate-300 bg-slate-50 px-3 py-2 text-xs text-slate-600">
      <p className="font-semibold text-slate-800">State (in-memory):</p>
      <ul className="mt-1 space-y-0.5">
        <li>
          Display name (user-chosen): <span className="font-mono text-slate-800">{displayName}</span>
        </li>
        <li>
          Avatar source:{" "}
          <span className={source === "animal" ? "font-semibold text-emerald-800" : "font-semibold text-slate-800"}>
            {source === "animal" ? "animal avatar" : "google profile picture"}
          </span>
        </li>
        <li>Hidden random suffix: stored separately — <span className="font-semibold text-slate-800">value hidden</span></li>
        <li>Animal seed: derived from display name + stored suffix — <span className="font-semibold text-slate-800">not shown</span></li>
      </ul>
    </div>
  );
}

function ResetButton({ onReset, disabled }: { onReset: () => void; disabled: boolean }) {
  return (
    <button
      type="button"
      onClick={onReset}
      disabled={disabled}
      className="inline-flex items-center gap-2 rounded-full border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
    >
      Reset to Google photo
    </button>
  );
}

function VariantA({
  source,
  seed,
  displayName,
  draftName,
  onDraftNameChange,
  onSaveName,
  onRandom,
  onUseAnimal,
  onReset,
}: {
  source: AvatarSource;
  seed: string;
  displayName: string;
  draftName: string;
  onDraftNameChange: (value: string) => void;
  onSaveName: () => void;
  onRandom: () => void;
  onUseAnimal: () => void;
  onReset: () => void;
}) {
  const previewSvg = useMemo(() => animalAvatarSvg(seed, 140), [seed]);
  const validName = draftName.trim().length >= 2 && draftName.trim().length <= 32;

  return (
    <div className="space-y-5">
      <p className="text-sm text-slate-600">
        <span className="font-semibold text-slate-900">Variant A — Profile card + live generator.</span> Display name is
        the one you choose. The animal avatar is generated from that name plus a hidden random number, kept separately
        and never shown. Random re-rolls the hidden number; Reset returns to your Google photo.
      </p>

      <div className="grid gap-5 lg:grid-cols-[340px_1fr]">
        <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
          <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">Your profile</p>

          <div className="mt-4 flex items-center gap-4">
            <Avatar source={source} seed={seed} size={72} />
            <div className="space-y-1">
              <p className="text-base font-semibold text-slate-900">{displayName}</p>
              <p className="text-sm text-slate-500">alex.reader@gmail.com</p>
              <SourceLabel source={source} />
            </div>
          </div>

          <div className="mt-5 border-t border-slate-100 pt-4">
            <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">Display name</p>
            <form
              className="mt-2 flex flex-wrap items-center gap-2"
              onSubmit={(event) => {
                event.preventDefault();
                if (validName) onSaveName();
              }}
            >
              <input
                type="text"
                value={draftName}
                onChange={(event) => onDraftNameChange(event.target.value)}
                minLength={2}
                maxLength={32}
                aria-label="Display name"
                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-emerald-700 focus:outline-none focus:ring-1 focus:ring-emerald-700"
              />
              <button
                type="submit"
                disabled={!validName}
                className="rounded-full bg-emerald-800 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-900 disabled:opacity-50"
              >
                Save name
              </button>
            </form>
            <p className="mt-1 text-[11px] text-slate-500">Changing it also changes the animal avatar (same hidden suffix).</p>
          </div>

          <div className="mt-4">
            <ResetButton onReset={onReset} disabled={source === "google"} />
            <p className="mt-2 text-xs text-slate-500">Reset restores your Google profile picture.</p>
          </div>
        </div>

        <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
          <p className="text-sm font-semibold text-slate-900">Animal avatar</p>
          <p className="mt-1 text-xs text-slate-500">
            Generated from your display name + a stored random number. The number is hidden — you only choose the name.
          </p>

          <div className="mt-4 grid gap-5 sm:grid-cols-[180px_1fr] items-start">
            <div className="flex flex-col items-center gap-2">
              <div className="rounded-2xl border border-slate-200 bg-slate-50 p-3">
                <span
                  className="inline-block overflow-hidden rounded-full"
                  style={{ width: 140, height: 140 }}
                  dangerouslySetInnerHTML={{ __html: previewSvg }}
                />
              </div>
              <span className="text-xs text-slate-500">Preview for “{displayName}”</span>
            </div>

            <div className="space-y-4">
              <div className="rounded-lg border border-slate-200 bg-slate-50 p-3 text-xs text-slate-600">
                <p>
                  Name used: <span className="font-mono font-semibold text-slate-800">{displayName}</span>
                </p>
                <p className="mt-1">
                  Hidden suffix: <span className="font-semibold text-slate-800">stored separately (not shown)</span>
                </p>
              </div>

              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  onClick={onRandom}
                  className="rounded-full border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50"
                  title="Re-roll the hidden number"
                >
                  🎲 Random
                </button>
                <span className="text-xs text-slate-500">Changes the animal without revealing the number.</span>
              </div>

              <button
                type="button"
                onClick={onUseAnimal}
                className="rounded-full bg-emerald-800 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-900"
              >
                Use this avatar
              </button>
            </div>
          </div>
        </div>
      </div>

      <NavPreview source={source} seed={seed} />
      <StatePanel source={source} displayName={displayName} />
    </div>
  );
}

export function AvatarPrototypeClient() {
  const [displayName, setDisplayName] = useState("Alex");
  const [draftName, setDraftName] = useState("Alex");
  const [hiddenSuffix, setHiddenSuffix] = useState(randomHiddenSuffix);
  const [source, setSource] = useState<AvatarSource>("google");

  const seed = seedFor(displayName, hiddenSuffix);

  function saveName() {
    const trimmed = draftName.trim();
    if (trimmed.length >= 2 && trimmed.length <= 32) setDisplayName(trimmed);
  }

  function reroll() {
    setHiddenSuffix(randomHiddenSuffix());
  }

  function reset() {
    setSource("google");
  }

  return (
    <div className="mx-auto max-w-6xl space-y-5 px-4 py-6 pb-16 sm:px-6">
      <div className="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
        <p className="font-semibold">THROWAWAY PROTOTYPE — Variant A (chosen), not production, no persistence.</p>
        <p className="mt-1">
          Display name is what the user chooses. The animal avatar seed is that name plus a hidden random number stored
          separately — the number is never shown. Random re-rolls it; Reset goes back to the Google profile picture.
          State is in-memory only (no DB/API).
        </p>
      </div>

      <header className="space-y-1">
        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-emerald-800">Profile (prototype)</p>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">Your avatar</h1>
        <p className="max-w-3xl text-sm text-slate-600">
          Signed in as <span className="font-medium text-slate-900">{displayName}</span> (alex.reader@gmail.com). Your
          Google profile picture is the default. Choose an animal avatar to replace it — reset anytime.
        </p>
      </header>

      <VariantA
        source={source}
        seed={seed}
        displayName={displayName}
        draftName={draftName}
        onDraftNameChange={setDraftName}
        onSaveName={saveName}
        onRandom={reroll}
        onUseAnimal={() => setSource("animal")}
        onReset={reset}
      />
    </div>
  );
}
