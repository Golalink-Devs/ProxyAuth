# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.3
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS build
WORKDIR /src

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.sum,target=go.sum \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download

ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /bin/server ./cmd/server

FROM alpine:3 AS final

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -s /sbin/nologin -u 10001 appuser \
    && mkdir -p /data \
    && chown appuser:appuser /data

COPY --from=build /bin/server /bin/server

ENV HOST=0.0.0.0 \
    PORT=8081 \
    DB_PATH=/data/tokens.db \
    GIN_MODE=release

USER appuser
VOLUME ["/data"]
EXPOSE 8081

HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
    CMD wget -qO- http://127.0.0.1:${PORT}/health >/dev/null || exit 1

ENTRYPOINT ["/bin/server"]
