# VPS Pilot hub: the Go server with the dashboard embedded.
#   docker build -t vps-pilot-hub --build-arg VERSION=$(git describe --tags --always) .
# See compose.yaml for running it.

# 1. Dashboard. Vite writes into ../server/cmd/app/dist (client/vite.config.ts).
FROM oven/bun:1 AS ui
WORKDIR /src/client
COPY client/package.json client/bun.lock ./
RUN bun install --frozen-lockfile
COPY client/ ./
RUN mkdir -p ../server/cmd/app && bun run build

# 2. Hub. modernc.org/sqlite is pure Go, so the binary is static (CGO off).
FROM golang:1.25-alpine AS hub
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=ui /src/server/cmd/app/dist ./cmd/app/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.Version=${VERSION}" -o /out/vps_pilot . \
 && mkdir -p /out/data

# 3. Runtime: no shell, CA certificates for SMTP, runs as uid 65532.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=hub /out/vps_pilot /vps_pilot
# Owned by the runtime user so a new named volume mounted here is writable.
COPY --from=hub --chown=65532:65532 /out/data /data
ENV DB_PATH=/data \
    TCP_SERVER_PORT=55001
VOLUME /data
# 8080: dashboard and API. 55001: agent channel (TLS).
EXPOSE 8080 55001
ENTRYPOINT ["/vps_pilot"]
