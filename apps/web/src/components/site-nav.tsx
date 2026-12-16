"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { NavAuth } from "@/components/community/nav-auth";

const LINKS = [
  { href: "/articles", label: "News" },
  { href: "/matches", label: "Match Center" },
  { href: "/community", label: "Community" },
];

/** The shared navigation between the news feed and the Match Center. */
export function SiteNav() {
  const pathname = usePathname();

  return (
    <header className="border-b border-slate-200 bg-white">
      <nav
        aria-label="Main"
        className="mx-auto flex max-w-4xl flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6"
      >
        <Link
          href="/articles"
          className="text-sm font-bold uppercase tracking-widest text-emerald-800"
        >
          Newsstand
        </Link>

        <ul className="flex items-center gap-1">
          {LINKS.map((link) => {
            const active = pathname === link.href || pathname.startsWith(`${link.href}/`);
            return (
              <li key={link.href}>
                <Link
                  href={link.href}
                  aria-current={active ? "page" : undefined}
                  className={
                    active
                      ? "inline-block rounded-full bg-emerald-800 px-3 py-1.5 text-xs font-semibold text-white"
                      : "inline-block rounded-full px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
                  }
                >
                  {link.label}
                </Link>
              </li>
            );
          })}
          <li>
            <NavAuth />
          </li>
        </ul>
      </nav>
    </header>
  );
}
