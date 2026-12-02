# MyTube

A lightweight, **read-only** personal YouTube library built as a **single static HTML page**. The collection lives in a human-editable YAML file tracked by Git; a build-time generator validates it, resolves available metadata, and inlines everything into `web/build/index.html`.

MyTube does not download or proxy video, does not write to your collection or Git repository, and has no accounts, analytics or sharing features. See [PROJECT.md](PROJECT.md) for the full specification and [AGENTS.md](AGENTS.md) for repository conventions.

## Quick start

```sh
cp data/videos.example.yaml data/videos.yaml
make deps
make generate
make build
```

Open `web/build/index.html` directly in a browser, or serve the directory:

```sh
python3 -m http.server 8000 --directory web/build
```

Then visit <http://localhost:8000>. Static HTTP hosting and direct `file://` opening are both supported. YouTube embeds are most reliable over HTTP(S); when opened from disk, the player shows a notice and the “Open on YouTube” link remains available.

Collection changes require a new build:

```sh
# edit data/videos.yaml
make generate
make build
```

There is no runtime server, API, filesystem watcher or live reload.

## Configuration

These variables are used by `make generate`, not by the finished page:

| Variable | Default | Purpose |
|---|---|---|
| `MYTUBE_CONFIG` | `./data/videos.yaml` | Path to the Git-managed collection YAML |
| `MYTUBE_CACHE` | `./cache` | Directory for derived metadata cache files |
| `MYTUBE_YOUTUBE_API_KEY` | unset | Optional YouTube Data API v3 key; never embedded in the page |

The generator also accepts `-out` (snapshot path) and `-timeout` (overall metadata timeout, default `2m`). No API keys or filesystem paths are written into the HTML.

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
- The YAML file is validated before any snapshot is written. On failure the generator exits with a useful error and the previous generated snapshot is left untouched.
- A `/shorts/` URL is the only Shorts signal. Bare IDs and `/watch/` URLs are classified as `unknown`, because the ID alone cannot encode the type. MyTube does not guess.
- Titles, channels, durations and thumbnails are derived data and do not belong in this file.

## Metadata strategy

Metadata retrieval sits behind a small `Provider` interface. Available fields are shown when present; failures produce a fallback card with the video ID and a YouTube link, never a missing collection entry.

| Provider | When used | Provides | Trade-offs |
|---|---|---|---|
| YouTube oEmbed | Always (default) | Title, channel, thumbnail | Public, no key or quota. No duration, no embeddability, no Shorts signal. Private/deleted videos return no metadata. |
| YouTube Data API v3 | When `MYTUBE_YOUTUBE_API_KEY` is set | Title, channel, thumbnail, duration, embeddability | Requires a key and has quotas; falls back to oEmbed on quota/rate errors. Still has no reliable Shorts field, so Shorts remain URL-hint based. |

Successful lookups are cached under `MYTUBE_CACHE/metadata/v1/<provider>/<id>.json` with atomic writes and a 24 h TTL; failures are cached for 1 h to avoid repeated requests on regeneration. A corrupt cache entry is ignored, not fatal. Requests have bounded timeouts and one bounded retry for transient errors.

Thumbnails are referenced directly from the provider’s HTTPS URL and cached by the browser rather than proxied. This keeps the build tooling small and avoids re-hosting video images.

## Embedded data

The generator writes `web/src/lib/generated/collection.json`, which Vite inlines into the page along with all CSS and JavaScript. The result is one file: `web/build/index.html`.

- No `/api/*` endpoints exist.
- No requests are made to a MyTube server at runtime.
- Filter state is kept in the URL fragment, so it survives reloads and works from `file://`.
- The generated JSON is derived data and is ignored by Git; regenerate it after every YAML change.

## Development

Requirements: Go 1.24+, Node 22+.

```sh
cp data/videos.example.yaml data/videos.yaml
make deps
make dev       # generate snapshot, then start the Vite dev server
```

Useful commands:

```sh
make generate  # YAML + metadata -> generated snapshot
make fmt       # gofmt + Prettier
make lint      # go vet + Prettier check + svelte-check
make test      # Go tests + Vitest
make build     # generate + single-file build + verification
make clean     # remove generated files and build output
```

All tests are deterministic: external HTTP is mocked or served by local `httptest` servers, and no API key or internet access is required.

## GitHub Pages deployment

A GitHub Actions workflow at `.github/workflows/deploy-pages.yml` builds and deploys the static page to GitHub Pages on pushes to `main` (or via manual dispatch).

Setup:

1. In the repository settings, enable **Pages** and set **Source** to **GitHub Actions**.
2. Ensure `data/videos.yaml` exists in the repository (the workflow copies `data/videos.example.yaml` as a fallback only for build setup; commit your real collection as `data/videos.yaml` for deployment).
3. Push to `main`, or run the workflow manually from the Actions tab.

The workflow runs `make deps` and `make build`, then uploads `web/build` as the Pages artifact. Builds use oEmbed only by default. To include YouTube Data API metadata, generate locally with `MYTUBE_YOUTUBE_API_KEY` set and commit/deploy the resulting `web/build/index.html` through your preferred static hosting path.

## Deployment

Upload `web/build/index.html` to any static host (GitHub Pages, nginx, Caddy, S3, etc.) or open it from disk. No reverse proxy to an application server is required; if you place it behind a proxy, serve the single file with normal static-file caching. No permissive CORS rules or runtime environment variables are needed.

## Project layout

```text
cmd/mytube-generate/   build-time snapshot generator
internal/config/       generator environment configuration
internal/collection/   YAML parsing and validation
internal/metadata/     provider interface, oEmbed/Data API, cache, service
internal/snapshot/     snapshot building and atomic writes
web/                   plain Vite + Svelte single-file frontend
data/                  example collection; your videos.yaml lives here
```

## License / scope

Personal project. Metadata and thumbnails remain the property of their respective owners; MyTube stores only references and derived snapshot data.
