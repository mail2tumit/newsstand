# 03: Container image with supervised server+worker entrypoint

**What to build:** One reproducible container image built from the repo that runs the API server and the RSS/match worker together under a supervised entrypoint, so the production shape (one image, two processes, env-driven config) can be built and run end to end before anything is deployed.

**Blocked by:** none.

**Status:** ready-for-agent

- [ ] A multi-stage container build from the repo root produces a small runtime image containing both the server and worker binaries; building it needs no machine-local state.
- [ ] The container entrypoint starts the API server and the worker together; if either process exits, the container exits (so the platform restarts the whole container visibly) instead of limping with one dead job.
- [ ] Signals (SIGTERM) reach both processes and shutdown stays bounded for both jobs, matching today's local behavior.
- [ ] Configuration is 12-factor env only: the image runs correctly with database URL, ports, and all Slice 1–4 env vars supplied from the environment, and with none of the dev-machine files present.
- [ ] Local proof: with only the image and a Postgres database, the container serves `/healthz`, runs one RSS cycle and one match-sync cycle (with a token supplied), and prod-mode boot without required config fails fast instead of starting (per ticket 01).
- [ ] Go tests, `go vet`, `gofmt`, and the build pass; the image build is documented in the ticket comments with exact commands and output.

## Comments
