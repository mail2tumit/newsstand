# syntax=docker/dockerfile:1

# --- Builder: pure-Go module (pgx + gin), CGO_ENABLED=0 static binaries ---
FROM golang:1.27-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS builder

WORKDIR /src

# Download modules first so code changes don't bust the dependency cache.
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api/ ./

# Release version stamped into the server binary (see internal/version).
# Render passes orchestrator env vars as build args when declared here;
# local builds fall back to the default (keep it in sync with the package).
ARG APP_VERSION=0.2.0

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X github.com/tumit/newsstand/apps/api/internal/version.Version=${APP_VERSION}" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/supervisor ./cmd/supervisor

# --- Runtime: CA certificates + tzdata for outbound HTTPS feeds, no shell ---
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab

COPY --from=builder /out/server /usr/local/bin/server
COPY --from=builder /out/worker /usr/local/bin/worker
COPY --from=builder /out/supervisor /usr/local/bin/supervisor

ENV GIN_MODE=release

# Informational only: the server binds $PORT (Render injects it; default 8080).
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/supervisor"]
