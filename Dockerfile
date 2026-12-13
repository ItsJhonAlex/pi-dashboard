# syntax=docker/dockerfile:1

FROM oven/bun:1 AS web
WORKDIR /src/web
COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY web/ ./
RUN bun run build

FROM golang:1.27.5-bookworm AS api
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY .git ./.git
ARG APP_VERSION=
RUN set -eux; \
  VERSION="${APP_VERSION}"; \
  if [ -z "$VERSION" ] && [ -d .git ]; then VERSION="$(git rev-parse --short HEAD)"; fi; \
  if [ -z "$VERSION" ]; then VERSION="unknown"; fi; \
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X pi-dashboard/internal/buildinfo.Version=${VERSION}" -o /out/api ./cmd/api

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=api /out/api /app/api
COPY --from=web /src/web/dist /app/static
ENV PORT=8080
ENV STATIC_DIR=/app/static
EXPOSE 8080
ENTRYPOINT ["/app/api"]
