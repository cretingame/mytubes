# MyTube

A lightweight, **read-only** self-hosted library for your favourite YouTube videos and Shorts. The collection lives in a human-editable YAML file tracked by Git; MyTube reads it, caches available metadata on disk and shows it in a minimalist responsive web interface.

MyTube does not download or proxy video, does not write to your collection or Git repository, and has no accounts, analytics or sharing features. See [PROJECT.md](PROJECT.md) for the full specification and [AGENTS.md](AGENTS.md) for repository conventions.

## Quick start (Docker Compose)

```sh
mkdir -p data cache
cp data/videos.example.yaml data/videos.yaml
# edit data/videos.yaml
docker compose up --build -d
```

Open <http://localhost:8080>. The collection mount is read-only; only the metadata cache is writable. To use a host directory for the cache instead of the included named volume, replace `mytube-cache:/cache` with `./cache:/cache` and make the directory writable by UID `10001` (`mkdir -p cache && chown 10001:10001 cache`).

For reverse-proxy deployment, keep the service bound to `127.0.0.1` (or an internal Docker network), expose it through your proxy and terminate TLS there. No permissive CORS rules are set; the frontend and API are served from the same origin.

## Configuration

| Variable | Default (local) | Container default | Purpose |
|---|---|---|---|
| `MYTUBE_CONFIG` | `./data/videos.yaml` | `/data/videos.yaml` | Path to the Git-managed collection YAML |
| `MYTUBE_CACHE` | `./cache` | `/cache` | Directory for derived metadata cache files |
| `MYTUBE_STATIC_DIR` | `./web/build` | `/app/web/build` | Directory containing the built frontend |
| `MYTUBE_ADDR` | `127.0.0.1` | `0.0.0.0` | Bind host/interface (no port) |
| `MYTUBE_PORT` | `8080` | `8080` | Bind port |
| `MYTUBE_YOUTUBE_API_KEY` | unset | unset | Optional YouTube Data API v3 key for richer metadata |

Never commit API keys. `.env` is ignored; see `.env.example`.

## Collection format

```yaml
videos:
  - id: "dQw4w9WgXcQ"          # bare 11-character ID
    favorite: true
    tags: [music]

  - id: "https://www.youtube.com/shorts/VIDEO_ID"  # URL form
    tags: [entertainment]
```

| Field | Type | Required | Meaning |
|---|---|---:|---|
| `videos` | list | yes | Collection entries |
| `id` | string | yes | YouTube ID or YouTube watch/shorts/live/embed URL |
| `favorite` | boolean | no | Defaults to `false` |
| `tags` | list of strings | no | Defaults to `[]` |

Rules:

- IDs are normalized to 11 characters; duplicate IDs, invalid IDs, unknown fields, malformed YAML and duplicate tags are rejected with the affected entry index in the error.
- The YAML file is validated at startup and on every reload. On failure MyTube keeps serving the last valid collection and logs the error. It never rewrites the file.
- Changes are detected by polling content hashes (1 s interval, 400 ms debounce). This works with atomic editor saves and Docker/network mounts; no filesystem watcher dependency is needed.
- A `/shorts/` URL is the only Shorts signal. Bare IDs and `/watch/` URLs are classified as `unknown`, because the ID alone cannot encode the type and YouTube also serves Shorts from watch URLs. This is deliberate: MyTube does not guess.
- Titles, channels, durations and thumbnails are derived data and do not belong in this file.

## Metadata strategy

Metadata retrieval sits behind a small `Provider` interface. Available fields are shown when present; failures produce a fallback card with the video ID and a YouTube link, never a missing collection entry.

| Provider | When used | Provides | Trade-offs |
|---|---|---|---|
| YouTube oEmbed | Always (default) | Title, channel, thumbnail | Public, no key or quota. No duration, no embeddability, no Shorts signal. Private/deleted videos return no metadata. |
| YouTube Data API v3 | When `MYTUBE_YOUTUBE_API_KEY` is set | Title, channel, thumbnail, duration, embeddability | Requires a key and has quotas; falls back to oEmbed on quota/rate errors. Still has no reliable Shorts field, so Shorts remain URL-hint based. |

Successful lookups are cached under `MYTUBE_CACHE/metadata/v1/<provider>/<id>.json` with atomic writes and a 24 h TTL; failures are cached for 1 h to avoid repeated requests. A corrupt cache entry is ignored, not fatal. Concurrent requests for the same video are deduplicated and at most four provider requests run in parallel. Each request has a bounded timeout and one bounded retry for transient errors.

Thumbnails are referenced directly from the provider's HTTPS URL and cached by the browser rather than proxied through MyTube. This keeps the server small and avoids re-hosting or bandwidth costs on a Raspberry Pi-class host.

## API

All endpoints are read-only.

| Endpoint | Purpose |
|---|---|
| `GET /api/health` | `{ "status", "videos", "lastReload", "metadataProvider" }` |
| `GET /api/videos` | `{ "videos": [...], "count": n }` |
| `GET /api/videos/{id}` | One video, or `404` |
| `GET /api/tags` | `{ "tags": [...] }` (sorted, unique) |

`GET /api/videos` query parameters:

- `q` — case-insensitive search over ID, title, channel and tags.
- `favorite` — `true` or `false`.
- `type` — `video`, `short` or `unknown`.
- `tag` — exact tag match (case-insensitive).
- `sort` — `recent` (YAML order, the default) or `title`. There is no added date, so `recent` does not claim chronological ordering.

Errors use `{ "error": { "code": "...", "message": "..." } }`; internal details and filesystem paths are never exposed.

## Development

Requirements: Go 1.24+, Node 22+.

```sh
cp data/videos.example.yaml data/videos.yaml
make deps

# Backend (terminal 1) — serves API and, if built, the frontend
make dev-backend

# Frontend dev server (terminal 2) — proxies /api to localhost:8080
make dev-frontend
```

Useful commands:

```sh
make fmt       # gofmt + frontend formatter
make lint      # go vet + svelte-check
make test      # Go tests + Vitest
make build     # Go binary + static frontend in web/build
make docker-up
```

All tests are deterministic: external HTTP is mocked or served by local `httptest` servers, and no API key or internet access is required.

## Project layout

```
cmd/mytube/            entrypoint, wiring, graceful shutdown
internal/config/       environment configuration
internal/collection/   YAML parsing, validation, safe reload store
internal/metadata/     provider interface, oEmbed/Data API, cache, service
internal/api/          read-only HTTP handlers and static frontend serving
web/                   SvelteKit + Tailwind frontend (static SPA build)
data/                  example collection; your videos.yaml lives here
```

## License / scope

Personal project. Metadata and thumbnails remain the property of their respective owners; MyTube stores only references and derived cache data.
