# syntax=docker/dockerfile:1

FROM node:22-alpine AS frontend
WORKDIR /web
COPY web/package.json web/package-lock.json* ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /mytube ./cmd/mytube

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 10001 -S mytube \
    && adduser -u 10001 -S -G mytube mytube \
    && mkdir -p /cache \
    && chown 10001:10001 /cache
COPY --from=backend /mytube /usr/local/bin/mytube
COPY --from=frontend /web/build /app/web/build
WORKDIR /app
USER 10001:10001

ENV MYTUBE_CONFIG=/data/videos.yaml \
    MYTUBE_CACHE=/cache \
    MYTUBE_STATIC_DIR=/app/web/build \
    MYTUBE_ADDR=0.0.0.0 \
    MYTUBE_PORT=8080

VOLUME ["/cache"]
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q -O - http://127.0.0.1:8080/api/health >/dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/mytube"]
