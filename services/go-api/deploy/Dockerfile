FROM golang:1.26.11-alpine AS build
ARG GIT_SHA=unknown
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w -X altune/go-api/internal/app/internal/wiring.buildCommit=${GIT_SHA}" -o /app ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache \
    ca-certificates \
    ffmpeg \
    chromaprint \
    nodejs \
    python3 \
    py3-pip \
    && pip3 install --no-cache-dir --break-system-packages "yt-dlp[default]==2026.11.23" bgutil-ytdlp-pot-provider==2.0.2 \
    && adduser -D -u 1000 altune

USER altune
COPY --from=build /app /app

HEALTHCHECK --interval=10s --timeout=5s --start-period=30s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:8000/health || exit 1

ENTRYPOINT ["/app"]
