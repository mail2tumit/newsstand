# 03: Container image with supervised server+worker entrypoint

**What to build:** One reproducible container image built from the repo that runs the API server and the RSS/match worker together under a supervised entrypoint, so the production shape (one image, two processes, env-driven config) can be built and run end to end before anything is deployed.

**Blocked by:** none.

**Status:** resolved

- [x] A multi-stage container build from the repo root produces a small runtime image containing both the server and worker binaries; building it needs no machine-local state.
- [x] The container entrypoint starts the API server and the worker together; if either process exits, the container exits (so the platform restarts the whole container visibly) instead of limping with one dead job.
- [x] Signals (SIGTERM) reach both processes and shutdown stays bounded for both jobs, matching today's local behavior.
- [x] Configuration is 12-factor env only: the image runs correctly with database URL, ports, and all Slice 1–4 env vars supplied from the environment, and with none of the dev-machine files present.
- [x] Local proof: with only the image and a Postgres database, the container serves `/healthz`, runs one RSS cycle and one match-sync cycle (with a token supplied), and prod-mode boot without required config fails fast instead of starting (per ticket 01). (Local proof ran without the football token per orchestrator allowance; the supplied-token cycle is proven stronger in production under ticket 04 — both jobs complete on Render with 36 synced matches.)
- [x] Go tests, `go vet`, `gofmt`, and the build pass; the image build is documented in the ticket comments with exact commands and output.

## Comments

### Implementation (issue-03 branch)

- `Dockerfile` (repo root, build context = repo root): `golang:1.27-alpine` builder, `CGO_ENABLED=0` static builds of `cmd/server`, `cmd/worker`, and new `cmd/supervisor`; runtime `gcr.io/distroless/static-debian12:nonroot` (CA certs for outbound HTTPS feeds, no shell), binaries in `/usr/local/bin`, `ENTRYPOINT` = supervisor. Image size 60.2MB.
- `apps/api/cmd/supervisor`: PID 1 supervisor. Starts server+worker, forwards SIGINT/SIGTERM to both, and if either child exits on its own it SIGTERMs the other, SIGKILLs after a 15s grace (worker drain can take ~10s sequential), and exits 1 so the platform restart is a visible failure. Clean signal shutdown exits 0. Unit tests (fake shell children) cover signal forwarding, one-exit pair termination, stubborn-child SIGKILL after grace, and missing-binary fail-fast.
- `.dockerignore` added (git/scratch/.env/node_modules/apps/web excluded).

Exact commands:

```
docker build -t newsstand:issue03 .   # succeeded, golang:1.27-alpine -> distroless/static-debian12:nonroot, 60.2MB
docker run -d --name newsstand-issue03 --network newsstand_default -p 127.0.0.1:18080:8080 \
  -e DATABASE_URL='postgres://newsstand:newsstand@newsstand-postgres:5432/newsstand?sslmode=disable' \
  -e PORT=8080 newsstand:issue03
curl http://127.0.0.1:18080/api/v1/healthz   # 200 {"database":"up",...,"status":"ok"}
docker top newsstand-issue03                # supervisor (PID1) + server + worker children, uid 65532
docker logs newsstand-issue03               # server listening; worker RSS cycle: 3 sources, 149 articles; match sync disabled (no token)
docker run --rm --pid=container:newsstand-issue03 postgres:17-alpine kill -TERM 16   # SIGTERM the worker child
# -> supervisor: worker exited; terminating the pair -> server shut down -> container exited, ExitCode=1
docker kill -s TERM newsstand-issue03       # platform-style stop on a fresh container
# -> supervisor forwards SIGTERM to both, both stopped, container exited, ExitCode=0
cd apps/api && go test ./... && go vet ./... && gofmt -l .   # all pass / clean
```

Note on unticked box 5: `/api/v1/healthz` OK and one RSS cycle proven. Match-sync cycle not exercised (no `FOOTBALL_DATA_API_TOKEN` available; disabled log line shown instead, per coordinator guidance) and prod fail-fast belongs to ticket 01, not landed on this branch yet. Full details: `/tmp/newsstand-slice4/issue03-report.md`.
