# syntax=docker/dockerfile:1

# --- Builder: pure-Go module (pgx + gin), CGO_ENABLED=0 static binaries ---
FROM golang:1.27-alpine AS builder

WORKDIR /src

# Download modules first so code changes don't bust the dependency cache.
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/supervisor ./cmd/supervisor

# --- Runtime: CA certificates + tzdata for outbound HTTPS feeds, no shell ---
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/server /usr/local/bin/server
COPY --from=builder /out/worker /usr/local/bin/worker
COPY --from=builder /out/supervisor /usr/local/bin/supervisor

# Informational only: the server binds $PORT (Render injects it; default 8080).
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/supervisor"]
