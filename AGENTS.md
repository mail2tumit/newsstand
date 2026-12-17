# AGENTS.md

## Agent skills

### Issue tracker

Local markdown under `.scratch/<feature-slug>/` (`spec.md`, then `issues/NN-<slug>.md`). See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical roles mapped 1:1 (needs-triage, needs-info, ready-for-agent, ready-for-human, wontfix). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

## Confirmation before implementation

Always ask for explicit confirmation before implementing. Plan first, show what will change, then wait for the user's yes before editing files, running migrations, or making any other change. Do not start implementation just because the user described a feature or answered clarifying questions.

## Process (must follow)

Before implementing any feature, always run `/to-spec` (create `.scratch/<feature-slug>/spec.md`) and `/to-tickets` (create numbered issues under `.scratch/<feature-slug>/issues/`). Do not start coding until both exist. This applies to every feature, no exceptions.

## Branch naming

Prefix branches with the slug of the AI model driving the work, replacing the old fixed `freebuff` prefix: `<model-slug>/<feature-slug>`. Derive the slug from the `PI_MODEL` env var (provider/model), lowercased with `/` replaced by `-` — e.g. `openrouter/free` → `openrouter-free/<feature>`. If `PI_MODEL` is unset, ask the user which model name to use instead of guessing.
