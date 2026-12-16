"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect } from "react";

export interface PrototypeVariantMeta {
  key: string;
  name: string;
}

interface PrototypeSwitcherProps {
  variants: PrototypeVariantMeta[];
  current: string;
}

/**
 * Throwaway floating bar for a UI prototype: cycles variants via ?variant=
 * with the on-screen arrows or the left/right arrow keys. Hidden from
 * production builds so a stray prototype merge cannot ship it.
 */
export function PrototypeSwitcher({ variants, current }: PrototypeSwitcherProps) {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  const index = Math.max(
    0,
    variants.findIndex((v) => v.key === current),
  );
  const active = variants[index];

  const go = useCallback(
    (step: number) => {
      const next = variants[(index + step + variants.length) % variants.length];
      const params = new URLSearchParams(searchParams.toString());
      params.set("variant", next.key);
      router.replace(`${pathname}?${params.toString()}`, { scroll: false });
    },
    [index, pathname, router, searchParams, variants],
  );

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      const target = event.target as HTMLElement | null;
      if (
        target &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable)
      ) {
        return;
      }
      if (event.key === "ArrowLeft") {
        event.preventDefault();
        go(-1);
      } else if (event.key === "ArrowRight") {
        event.preventDefault();
        go(1);
      }
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [go]);

  if (process.env.NODE_ENV === "production") {
    return null;
  }

  return (
    <div className="fixed inset-x-0 bottom-4 z-50 flex justify-center px-4">
      <div className="flex items-center gap-2 rounded-full border border-slate-700 bg-slate-900 px-2 py-1.5 text-sm text-white shadow-lg">
        <button
          type="button"
          onClick={() => go(-1)}
          aria-label="Previous variant"
          className="flex h-8 w-8 items-center justify-center rounded-full hover:bg-slate-700"
        >
          ←
        </button>
        <span className="min-w-[13rem] text-center text-xs font-medium">
          <span className="mr-1 rounded-full bg-emerald-500 px-1.5 py-0.5 font-bold text-slate-900">
            {active?.key ?? current}
          </span>
          {active?.name ?? "Unknown variant"} · prototype
        </span>
        <button
          type="button"
          onClick={() => go(1)}
          aria-label="Next variant"
          className="flex h-8 w-8 items-center justify-center rounded-full hover:bg-slate-700"
        >
          →
        </button>
      </div>
    </div>
  );
}
