"use client";

import { useEffect, useState } from "react";

const readerFormat = new Intl.DateTimeFormat(undefined, {
  weekday: "short",
  day: "numeric",
  month: "short",
  hour: "2-digit",
  minute: "2-digit",
  timeZoneName: "short",
});

interface KickoffTimeProps {
  /** The kick-off timestamp, as the API returns it. */
  iso: string;
  /** The server-rendered, UTC-labelled label to show until hydration. */
  fallback: string;
  className?: string;
}

/**
 * Renders kick-off time in UTC on the server, then reformats it to the
 * reader's own timezone after hydration. A Server Component cannot see the
 * browser's timezone, so the upgrade happens here with `Intl` only.
 */
export function KickoffTime({ iso, fallback, className }: KickoffTimeProps) {
  const [label, setLabel] = useState(fallback);

  useEffect(() => {
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
      return;
    }
    setLabel(readerFormat.format(date));
  }, [iso]);

  return (
    <time dateTime={iso} className={className}>
      {label}
    </time>
  );
}
