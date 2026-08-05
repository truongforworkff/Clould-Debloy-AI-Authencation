# ---------- build stage ----------
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Dependencies first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Static binary: no libc dependency, so the runtime stage can stay minimal.
RUN CGO_ENABLED=0 GOOS=linux go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/server \
        ./cmd/server

# ---------- runtime stage ----------
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata wget \
    && adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/server /app/server

USER appuser

ENV APP_PORT=8081
EXPOSE 8081

HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD wget -qO- "http://127.0.0.1:${APP_PORT}/healthz" || exit 1

ENTRYPOINT ["/app/server"]
