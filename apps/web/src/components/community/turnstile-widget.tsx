"use client";

import { forwardRef, useEffect, useImperativeHandle, useRef } from "react";

export interface TurnstileHandle {
  /** Discards the current token so a fresh one is issued for the next write. */
  reset: () => void;
}

interface TurnstileApi {
  render: (
    container: HTMLElement,
    options: {
      sitekey: string;
      callback?: (token: string) => void;
      "expired-callback"?: () => void;
      "error-callback"?: () => void;
    },
  ) => string;
  reset: (widgetId?: string) => void;
  remove: (widgetId: string) => void;
}

declare global {
  interface Window {
    turnstile?: TurnstileApi;
  }
}

let scriptPromise: Promise<TurnstileApi> | null = null;

function loadTurnstile(): Promise<TurnstileApi> {
  if (!scriptPromise) {
    scriptPromise = new Promise<TurnstileApi>((resolve, reject) => {
      if (window.turnstile) {
        resolve(window.turnstile);
        return;
      }
      const script = document.createElement("script");
      script.src = "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit";
      script.async = true;
      script.onload = () => {
        if (window.turnstile) {
          resolve(window.turnstile);
        } else {
          reject(new Error("Turnstile failed to load"));
        }
      };
      script.onerror = () => reject(new Error("Turnstile failed to load"));
      document.head.appendChild(script);
    });
  }
  return scriptPromise;
}

interface TurnstileWidgetProps {
  onTokenChange?: (token: string | null) => void;
}

/**
 * Cloudflare Turnstile widget. Only the public site key reaches the browser;
 * with no key configured (local development) it renders nothing and reports
 * no token, mirroring the API skipping verification when its secret is unset.
 */
export const TurnstileWidget = forwardRef<TurnstileHandle, TurnstileWidgetProps>(
  function TurnstileWidget({ onTokenChange }, ref) {
    const containerRef = useRef<HTMLDivElement>(null);
    const widgetIdRef = useRef<string | null>(null);
    const callbackRef = useRef(onTokenChange);
    callbackRef.current = onTokenChange;

    const siteKey = process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY ?? "";

    useImperativeHandle(ref, () => ({
      reset: () => {
        if (widgetIdRef.current && window.turnstile) {
          window.turnstile.reset(widgetIdRef.current);
        }
        callbackRef.current?.(null);
      },
    }));

    useEffect(() => {
      if (!siteKey || !containerRef.current) {
        return;
      }
      let cancelled = false;
      loadTurnstile()
        .then((turnstile) => {
          if (cancelled || !containerRef.current || widgetIdRef.current) {
            return;
          }
          widgetIdRef.current = turnstile.render(containerRef.current, {
            sitekey: siteKey,
            callback: (token) => callbackRef.current?.(token),
            "expired-callback": () => callbackRef.current?.(null),
            "error-callback": () => callbackRef.current?.(null),
          });
        })
        .catch(() => {
          if (!cancelled) {
            callbackRef.current?.(null);
          }
        });
      return () => {
        cancelled = true;
        if (widgetIdRef.current && window.turnstile) {
          window.turnstile.remove(widgetIdRef.current);
          widgetIdRef.current = null;
        }
      };
    }, [siteKey]);

    if (!siteKey) {
      return null;
    }

    return <div ref={containerRef} className="min-h-[65px]" />;
  },
);

/** Whether a Turnstile site key is configured for this deployment. */
export function turnstileEnabled(): boolean {
  return Boolean(process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY);
}
