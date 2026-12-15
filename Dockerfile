FROM golang:1.25-bookworm AS builder

WORKDIR /src

ENV CGO_ENABLED=0
ENV GOMAXPROCS=2
ENV GOGC=50
ENV GODEBUG=http2client=0

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -p=2 -trimpath -o /out/marketdendem ./cmd/server

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /out/marketdendem /usr/local/bin/marketdendem

USER 10001:10001

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/marketdendem"]
