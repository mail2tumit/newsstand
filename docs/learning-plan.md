# Newsstand — Slice-by-Slice Learning Plan

This project is structured so you learn **one concept layer at a time** without getting overwhelmed. We never jump ahead to the next slice until you've inspected the code, run it locally, and asked any questions you have.

## Our Learning Rhythm (Every Slice)

1. **Plan & Explain:** Agree on what this slice adds and why.
2. **Build Together:** Implement only this slice's minimal working path.
3. **Walkthrough & Compare:** Map new Next.js / Go / public-web patterns back to your Angular + Spring Boot + Liquibase background.
4. **Pause for Q&A & Hands-on Check:** You run the commands, poke at the code, and ask questions before unlocking the next slice.

---

## Slice 0 — Skeleton, Contract & Local Dev (Current)
**Goal:** Make one command start Postgres, generate types from OpenAPI, and prove Next.js <-> Gin <-> Postgres talk end-to-end.

* **What gets built:**
  * `mise.toml` (pins Go, Node, pnpm, `sqlc`, `goose`, `oapi-codegen` + shared tasks)
  * `docker-compose.yml` (local PostgreSQL 17)
  * `contracts/openapi.yaml` (`/api/v1/healthz`)
  * `apps/api` (Go Gin server + `sqlc` + `goose` initial migration + generated OpenAPI types)
  * `apps/web` (Next.js App Router + Tailwind CSS + `/api/*` proxy + live health status)
  * `.github/workflows/ci.yml` (path-filtered CI checks)
* **What you learn:**
  * How a polyglot monorepo shares one OpenAPI spec across Go and TypeScript.
  * How `mise.toml` replaces ad-hoc shell scripts and aligns tool versions.
  * Next.js App Router basics (`app/layout.tsx`, `app/page.tsx` Server Component) and why `/api/*` rewrites avoid CORS headaches.
  * Go project layout (`cmd/server`, `internal/`) vs Spring Boot packages.

---

## Slice 1 — News Feed (Next.js Mock UI -> Real Gin + RSS + Postgres)
**Goal:** Learn Next.js App Router UI & Server Components without backend pressure first, then replace the mock with real Go + Postgres + RSS sync.

* **Part A (1–2 days — Next.js focus with typed mock):**
  * Add `/articles` & `/articles/[slug]` endpoints to `contracts/openapi.yaml`.
  * Build the Newsstand feed UI, league/club filters, and article preview page using typed mock data matching the OpenAPI schema.
  * Learn: Server Components vs `'use client'` components, App Router dynamic routes, `loading.tsx`, `error.tsx`, Tailwind + `shadcn/ui`.
* **Part B (Go + Postgres + RSS Sync):**
  * Write `goose` SQL migration for `articles` and `sources` tables (like Liquibase SQL changelogs).
  * Write SQL queries and generate type-safe Go code with `sqlc`.
  * Build a Go background worker fetching football RSS feeds (BBC/ESPN/Guardian) into Postgres.
  * Connect Next.js Server Components with ISR (`next: { revalidate: 60 }`) + `generateMetadata` for SEO.

---

## Slice 2 — Match Center (External API Sync -> Postgres)
**Goal:** Integrate `football-data.org` free tier safely without exposing API keys or hitting rate limits on user traffic.

* **What gets built:**
  * `goose` migrations for `competitions`, `teams`, and `matches`.
  * Go sync worker polling `football-data.org` on a schedule and upserting fixtures/standings.
  * Next.js `/matches` and `/matches/[id]` pages + Match Center navigation.
* **What you learn:**
  * Caching external rate-limited APIs in PostgreSQL (database-as-shield pattern).
  * Go `context.Context` cancellation, HTTP client timeouts, and graceful shutdown.
  * Next.js parallel data fetching and caching boundaries.

---

## Slice 3 — Google OAuth & Community Threads
**Goal:** Add real user login and interactive community discussions across both articles and matches.

* **What gets built:**
  * Google OAuth callback in Gin -> `HttpOnly` JWT session cookie.
  * `users`, `comments` (1-level `parent_id`), and `reactions` tables via `goose` + `sqlc`.
  * Next.js client mutations with **TanStack Query** (optimistic upvotes, comment replies, favorite club badge, edit/delete own comment).
  * **Cloudflare Turnstile** verification on comment/reaction writes + Gin per-IP rate limiter.
* **What you learn:**
  * Why `HttpOnly` cookies + Next.js proxy beat `localStorage` JWTs for SSR apps.
  * Client state & optimistic updates in TanStack Query (coming from Angular RxJS).
  * Bot/spam defense for public community endpoints.

---

## Slice 4 — Public Deploy, Cloudflare & Portfolio Polish
**Goal:** Ship live to the internet and package the repo for technical interviews.

* **What gets built:**
  * Deploy `apps/web` to Vercel and `apps/api` to Render/Fly.io connected to Neon/Supabase Postgres.
  * Configure Cloudflare DNS, Turnstile keys, and R2 media/avatar storage.
  * Add `Cache-Control` headers on public Gin GET endpoints.
  * Write an interviewer-ready root `README.md` with architecture diagram and local setup.
* **What you learn:**
  * DNS, TLS, CDN cache headers, and object storage (Cloudflare R2) in production.
  * How to walk interviewers through your trade-offs (monorepo, OpenAPI, `sqlc`, RSS/API caching, `HttpOnly` auth).
