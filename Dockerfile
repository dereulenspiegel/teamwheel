# syntax=docker/dockerfile:1

# The build stage runs on the build machine's own architecture and cross-compiles for each
# target, so multi-arch builds (amd64 + arm64) need no emulation and stay fast.
FROM --platform=$BUILDPLATFORM golang:1.27 AS builder
ARG TARGETOS TARGETARCH
ARG VERSION=dev

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o teamwheel . \
 && mkdir -p /app/data

FROM scratch

WORKDIR /app
COPY --from=builder /app/teamwheel .
# The server doesn't create its data directory, so ship an empty one that the runtime user owns.
COPY --from=builder --chown=65532:65532 /app/data ./data

USER 65532:65532
ENV TEAMWHEEL_LISTENADDR=:7079 \
    TEAMWHEEL_DATADIR=/app/data
EXPOSE 7079
VOLUME /app/data

ENTRYPOINT ["/app/teamwheel"]
