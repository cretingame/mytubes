# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS generator
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY data/videos.yaml /data/videos.yaml
# The collection is a build-time input. Docker builds use oEmbed only; richer
# Data API metadata can be generated locally with make generate instead.
RUN MYTUBE_CONFIG=/data/videos.yaml \
    MYTUBE_CACHE=/cache \
    go run ./cmd/mytube-generate -out web/src/lib/generated/collection.json

FROM node:22-alpine AS frontend
WORKDIR /web
COPY web/package.json web/package-lock.json* ./
RUN npm ci
COPY web/ ./
COPY --from=generator /src/web/src/lib/generated/collection.json ./src/lib/generated/collection.json
RUN npm run build

FROM nginxinc/nginx-unprivileged:1.27-alpine
COPY --from=frontend /web/build/index.html /usr/share/nginx/html/index.html
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q -O - http://127.0.0.1:8080/ >/dev/null || exit 1
