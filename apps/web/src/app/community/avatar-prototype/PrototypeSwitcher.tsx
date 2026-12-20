"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useEffect } from "react";

export type VariantKey = "A" | "B" | "C";

export const VARIANT_NAMES: Record<VariantKey, string> = {
  A: "Profile card picker",
  B: "Inline chooser",
  C: "Compare & confirm",
};

export function normalizeVariant(value: string | null): VariantKey {
  if (value === "B" || value === "C") return value;
  return "A";
}

function nextVariant(current: VariantKey, dir: -1 | 1): VariantKey {
  const order: VariantKey[] = ["A", "B", "C"];
  const idx = order.indexOf(current);
  return order[(idx + dir + order.length) % order.length];
}

/** Floating prototype-only variant switcher. Hidden in production. */
export function PrototypeSwitcher({ current }: { current: VariantKey }) {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  function go(dir: -1 | 1) {
    const params = new URLSearchParams(searchParams.toString());
    params.set("variant", nextVariant(current, dir));
    router.replace(`${pathname}?${params.toString()}`);
  }

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const target = e.target as HTMLElement | null;
      if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.isContentEditable)) {
        return;
      }
      if (e.key === "ArrowLeft") go(-1);
      if (e.key === "ArrowRight") go(1);
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  if (process.env.NODE_ENV === "production") return null;

  return (
    <div className="fixed bottom-5 left-1/2 z-50 flex -translate-x-1/2 items-center gap-3 rounded-full border border-slate-300 bg-slate-900/95 px-3 py-2 text-white shadow-xl backdrop-blur">
      <button
        type="button"
        onClick={() => go(-1)}
        aria-label="Previous variant"
        className="flex h-9 w-9 items-center justify-center rounded-full bg-white/10 text-lg hover:bg-white/20"
      >
        ←
      </button>
      <div className="min-w-[220px] text-center">
        <p className="text-[10px] font-semibold uppercase tracking-[0.2em] text-emerald-300">Prototype variant</p>
        <p className="text-sm font-semibold">
          {current} <span className="font-normal text-slate-200">({VARIANT_NAMES[current]})</span>
        </p>
      </div>
      <button
        type="button"
        onClick={() => go(1)}
        aria-label="Next variant"
        className="flex h-9 w-9 items-center justify-center rounded-full bg-white/10 text-lg hover:bg-white/20"
      >
        →
      </button>
    </div>
  );
}
