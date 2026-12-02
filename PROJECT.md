# MyTube — Project Specification

## 1. Overview

**MyTube** is a lightweight, read-only personal library for favourite YouTube videos and Shorts, delivered as **one static HTML page**.

The collection is maintained outside the website in a YAML file tracked by Git. A build-time generator reads and validates that file, resolves available metadata, and inlines the resulting data, CSS and JavaScript into a single `index.html`. The finished page can be uploaded to any static host or opened directly from disk.

MyTube is a personal video bookmark library, not a replacement YouTube client.

## 2. Goals

- Browse a personal collection of YouTube videos and Shorts.
- Keep the collection in a human-editable, Git-versioned YAML file.
- Display thumbnails and available metadata.
- Search by title, channel and tags.
- Filter by video type, favourites and tags.
- Open a video in an embedded YouTube player or on YouTube.
- Work well on desktop and iPhone-sized screens.
- Produce one self-contained HTML file for simple static deployment.
- Remain lightweight enough to generate on a Raspberry Pi-class machine.

## 3. Explicit non-goals

Do not implement these unless requested later:

- Adding videos through the web interface.
- Editing or deleting collection entries through the website or build output.
- Downloading, proxying, or re-hosting YouTube videos.
- User accounts, multi-user access, or public sharing.
- Social features, comments, recommendations, or ratings.
- A database.
- Automatic Git commits, pushes, or pulls.
- A runtime HTTP API or server-side collection watcher.
- Live reload of YAML changes in the finished page.

The website is read-only with respect to the collection.

## 4. Technology direction

| Area | Technology |
|---|---|
| Generator | Go |
| Frontend | Plain Vite + Svelte 5 |
| Styling | Tailwind CSS |
| Collection format | YAML |
| Source of truth | Git repository containing the YAML file |
| Derived cache | Filesystem, build-time only |
| Output | One inlined `index.html` |
| Deployment | Any static host, or GitHub Pages |

SvelteKit was removed because its adapter injects a boot script and modulepreload links after Vite runs, which prevents a genuinely single-file build. A plain Vite entry point keeps the same Svelte components while letting `vite-plugin-singlefile` inline every asset.

## 5. Collection lifecycle

The user maintains a Git repository containing the collection file. MyTube:

1. Reads and validates the configured YAML file during generation.
2. Resolves metadata through the configured providers and cache.
3. Writes an atomic snapshot JSON file.
4. Builds a single HTML page with the snapshot inlined.
5. Never writes to the YAML file or performs Git operations.

The finished page does not read the YAML file, watch it, or reload it. Updating the collection requires running the generator and rebuilding the page. This is documented as an explicit trade-off for static deployment.

## 6. YAML data format

Use YAML as the canonical collection format. The schema is intentionally small.

```yaml
videos:
  - id: "dQw4w9WgXcQ"
    favorite: true
    tags:
      - music

  - id: "https://www.youtube.com/shorts/VIDEO_ID_2"
    tags:
      - entertainment
```

| Field | Type | Required | Meaning |
|---|---|---|---|
| `videos` | list | yes | Collection entries |
| `id` | string | yes | YouTube video ID or supported YouTube URL |
| `favorite` | boolean | no | Defaults to `false` |
| `tags` | list of strings | no | Defaults to an empty list |

Use the YouTube video ID as the stable unique identifier. Reject duplicate IDs, invalid IDs, unknown fields, malformed YAML and malformed entries with clear errors including the affected entry index.

Do not store retrievable metadata in the canonical YAML.

### Shorts classification

Shorts are a display classification derived from the `id` form. Only a `/shorts/` URL is treated as a reliable signal; bare IDs and watch URLs are classified as `unknown`. MyTube does not guess from duration.

## 7. YouTube metadata

Metadata is derived data, not the source of truth.

Display the following when available:

- Video title.
- Channel / author name.
- Thumbnail.
- Duration.
- Video type (regular video, Short, or unknown).
- YouTube URL.

### Retrieval strategy

Metadata retrieval sits behind a small `Provider` interface so implementations can be replaced independently.

- YouTube oEmbed is always available and is the default. It supplies title, channel and thumbnail, but no duration, embeddability or Shorts signal.
- An optional YouTube Data API v3 provider adds duration and embeddability and falls back to oEmbed on quota or rate errors.
- Tests mock external HTTP; no test depends on live YouTube access.

### Failure handling

- Metadata may be missing, private, deleted, region-restricted or temporarily unavailable.
- A failure must not remove a collection entry: the page shows a fallback card with the ID and a YouTube link.
- Transient failures receive one bounded retry.
- Requests use bounded timeouts and bounded concurrency.

### Cache

- `MYTUBE_CACHE` configures the derived metadata cache.
- Entries live under `MYTUBE_CACHE/metadata/v1/<provider>/<id>.json`.
- Writes are atomic; success TTL is 24 h and failure TTL is 1 h.
- Corrupt cache entries are ignored and never prevent generation.
- Thumbnails are referenced by HTTPS URL and cached by the browser, not re-hosted.

## 8. Generator requirements

The Go generator is responsible for:

- Loading and validating YAML.
- Retrieving and caching metadata.
- Building the embedded snapshot.
- Writing it atomically.

It exposes no HTTP server, API or reload watcher. It accepts `-out` for the snapshot path and `-timeout` for the overall metadata budget.

The snapshot shape is:

```json
{
  "generatedAt": "2026-11-29T12:00:00Z",
  "provider": "oembed",
  "videos": [
    {
      "id": "dQw4w9WgXcQ",
      "favorite": false,
      "tags": [],
      "metadata": {
        "available": true,
        "title": "Example video",
        "channel": "Example channel",
        "thumbnailUrl": "https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg",
        "durationSeconds": 212,
        "durationLabel": "3:32",
        "type": "unknown",
        "watchUrl": "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
        "embedUrl": "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ",
        "embeddable": true
      }
    }
  ],
  "tags": []
}
```

## 9. Frontend requirements

The visual direction is minimalist. Thumbnails are the primary focus, with restrained metadata and little clutter.

### Layout

- Responsive video-card grid.
- Compact navigation.
- Search field.
- Filters for All, Favourites, Videos, Shorts and Other.
- Tag filtering and YAML-order/title sorting.
- Dark theme by default; light theme can be selected.
- Comfortable desktop and iPhone-sized layouts.

Filter state is stored in the URL fragment so it works from static HTTP hosting and direct file opening without server rewrites.

### Video cards

Each card shows, when available:

- Thumbnail.
- Duration badge.
- Title.
- Channel name.
- Favourite indicator.
- Shorts indicator.

Regular videos use a 16:9 thumbnail; Shorts use a portrait treatment. Thumbnails are never distorted.

### Playback

Selecting a card opens a focused modal with a YouTube embed when possible. An obvious “Open on YouTube” link is always present.

Because YouTube may reject embeds from `file://`, the modal explains this and keeps the direct link available. Video streams are never downloaded or proxied.

### UX states

Explicit states are implemented for:

- Empty collection.
- No search/filter results.
- Metadata unavailable.
- Thumbnail unavailable.
- Invalid generated snapshot.

There is no loading or API error state because data is embedded before the page starts. The interface is keyboard accessible, touch-friendly and respects reduced-motion preferences.

## 10. Build and deployment

`make build` runs the generator, builds the frontend and verifies that the output contains no external scripts, stylesheets or API references. The result is exactly one file: `web/build/index.html`.

Deployment options:

- Copy the file to any static host.
- Serve its directory with a simple local static server.
- Open the file directly from disk.
- Deploy automatically to GitHub Pages via the included workflow.

A GitHub Actions workflow builds the page and publishes `web/build` to GitHub Pages on pushes to `main` (or manual dispatch). The YAML collection is a build-time input; the published site contains only the generated static page.

## 11. Configuration and environment variables

| Variable | Purpose |
|---|---|
| `MYTUBE_CONFIG` | Path to the collection YAML file |
| `MYTUBE_CACHE` | Path to derived metadata cache |
| `MYTUBE_YOUTUBE_API_KEY` | Optional Data API key, used only during generation |

Generator flags:

| Flag | Purpose |
|---|---|
| `-out` | Snapshot output path |
| `-timeout` | Overall metadata retrieval timeout |

Never commit API keys. `.env` is ignored; see `.env.example`. GitHub Pages builds use oEmbed only by default (no API key configured); use local generation with `MYTUBE_YOUTUBE_API_KEY` for Data API metadata before deploying.

## 12. Testing and quality

Automated tests cover:

- YAML parsing and schema validation.
- Duplicate and invalid video IDs.
- Defaults for optional fields.
- Metadata provider parsing and error handling.
- Cache reads, writes and corruption handling.
- Snapshot generation, atomic writes and unavailable-metadata fallbacks.
- Embedded snapshot normalization.
- Hash-based filter parsing.
- View states and frontend filtering/sorting.
- Component behaviour for cards, modal, links and keyboard handling.

All external HTTP is mocked or served locally. Tests require no network access or credentials.

Documented commands:

```sh
make deps
make generate
make dev
make fmt
make lint
make test
make build
make clean
```

## 13. Implementation decisions

1. **Single-file output.** Plain Vite + Svelte replaces SvelteKit because adapter-injected boot scripts and modulepreload links cannot be inlined by the single-file plugin. The result is verified by a build script.
2. **Build-time metadata.** The generator reuses the existing provider and cache code. The page makes no runtime metadata or API requests.
3. **Hash-based filters.** URL fragments replace query-string navigation so filters work from both static hosting and `file://`.
4. **No live reload.** Rebuilding is the explicit, documented replacement for the previous YAML polling store.
5. **Provider stack.** oEmbed remains the default; the optional Data API adds duration and embeddability with oEmbed fallback.
6. **Shorts classification.** Only `/shorts/` URLs are treated as Shorts; everything else is `unknown`.
7. **Thumbnails.** HTTPS thumbnails are used directly and cached by the browser; MyTube never proxies them.
8. **Static deployment.** The build output is a single `index.html` that can be hosted on GitHub Pages or any static host; the GitHub Actions workflow publishes `web/build` automatically.

## 14. Acceptance criteria

- `make generate` validates a YAML collection and writes a snapshot.
- Invalid YAML produces a useful error and does not replace a previous snapshot.
- Metadata failures leave entries visible with fallback cards.
- `make build` produces one self-contained `web/build/index.html`.
- The page displays the collection in a responsive minimalist grid.
- Users can search and filter by favourite, type and tag.
- A video can be opened in an embed or directly on YouTube.
- The page works from static HTTP hosting and from direct file opening.
- The application never modifies the YAML file or performs Git operations.
- Automated tests pass without accessing YouTube.
