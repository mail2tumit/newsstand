// PROTOTYPE switcher — floating bottom bar to cycle ?variant= values.
// Hidden in production builds.
"use client";

import { useCallback, useEffect } from "react";
import { useRouter, useSearchParams } from "next/navigation";

export interface PrototypeVariant {
  key: string;
  label: string;
}

export function PrototypeSwitcher({ variants, current }: { variants: PrototypeVariant[]; current: string }) {
  const router = useRouter();
  const searchParams = useSearchParams();

  const go = useCallback((key: string) => {
    const params = new URLSearchParams(searchParams.toString());
    params.set("variant", key);
    router.replace(`?${params.toString()}`, { scroll: false });
  }, [router, searchParams]);

  const index = Math.max(0, variants.findIndex((v) => v.key === current));
  const cycle = useCallback((dir: 1 | -1) => {
    const next = variants[(index + dir + variants.length) % variants.length];
    if (next) go(next.key);
  }, [index, variants, go]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || (e.target as HTMLElement)?.isContentEditable) return;
      if (e.key === "ArrowRight") cycle(1);
      if (e.key === "ArrowLeft") cycle(-1);
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [cycle]);

  if (process.env.NODE_ENV === "production") return null;

  const active = variants[index];
  return (
    <div className="fixed bottom-4 left-1/2 z-50 flex -translate-x-1/2 items-center gap-2 rounded-full bg-slate-900 px-2 py-1.5 text-white shadow-2xl">
      <button type="button" aria-label="Previous variant" onClick={() => cycle(-1)} className="rounded-full px-3 py-1 text-lg leading-none hover:bg-slate-700">‹</button>
      <span className="min-w-44 text-center text-sm font-semibold">
        PROTOTYPE {active?.key} — {active?.label}
      </span>
      <button type="button" aria-label="Next variant" onClick={() => cycle(1)} className="rounded-full px-3 py-1 text-lg leading-none hover:bg-slate-700">›</button>
    </div>
  );
}
