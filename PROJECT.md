# MyTube — Project Specification

## 1. Overview

**MyTube** is a lightweight, self-hosted, read-only website for browsing a personal collection of favourite YouTube videos and YouTube Shorts.

The collection is maintained outside the website in a YAML file tracked by Git. MyTube reads that file, retrieves or caches available video metadata, and presents the collection through a minimalist responsive web interface.

The project is a personal video bookmark library, not a replacement YouTube client.

## 2. Goals

- Browse a personal collection of YouTube videos and Shorts.
- Keep the collection in a human-editable, Git-versioned YAML file.
- Display thumbnails and available metadata.
- Search by title and channel.
- Filter by video type, favourites, and tags.
- Open a video in an embedded YouTube player or on YouTube.
- Work well on desktop and iPhone-sized screens.
- Be simple to deploy in a homelab using Docker Compose.
- Remain lightweight enough for a Raspberry Pi-class server.

## 3. Explicit non-goals

Do not implement these unless requested later:

- Adding videos through the web interface.
- Editing or deleting collection entries through the website or API.
- Downloading, proxying, or re-hosting YouTube videos.
- User accounts, multi-user access, or public sharing.
- Social features, comments, recommendations, or ratings.
- A database for the initial version.
- Automatic Git commits, pushes, or pulls.
- A browser extension or mobile native application.

The website and API are read-only with respect to the collection.

## 4. Technology direction

Preferred stack:

| Area | Technology |
|---|---|
| Backend | Go |
| Frontend | SvelteKit |
| Styling | Tailwind CSS |
| Collection format | YAML |
| Source of truth | Git repository containing the YAML file |
| Derived cache | Filesystem |
| Deployment | Docker / Docker Compose |
| Client experience | Responsive web application; PWA support may be added if useful |

Use stable, mutually compatible versions at implementation time. Document chosen versions and setup instructions.

Avoid introducing a database for the initial implementation. The in-memory parsed collection plus filesystem cache should be sufficient.

## 5. Repository and collection lifecycle

The user maintains a Git repository containing the collection file. The repository may be cloned or checked out on the host and mounted into the container.

MyTube:
1. Reads the configured YAML file at startup.
2. Parses and validates the complete collection.
3. Loads it into memory.
4. Retrieves metadata as needed and caches derived results.
5. Watches the YAML file for changes.
6. Reloads the collection after a change, without requiring a restart.

MyTube must never modify the YAML file or perform Git operations. Git synchronization and editing are the user's responsibility.

### Configuration path

Use an environment variable such as:

- `MYTUBE_CONFIG`: path to the YAML file; default may be `./data/videos.yaml`.

### Reload behavior

- Detect changes by polling file content hashes, or watch the parent directory where required by the chosen filesystem watcher implementation. Polling is the implemented choice; it tolerates atomic saves and Docker/network mounts without an extra dependency.
- Debounce multiple events caused by editors' atomic-save behavior.
- Parse and validate into a temporary value.
- Swap the active collection only after the new file is fully valid.
- If parsing or validation fails, keep serving the last valid collection and log a useful error.
- Provide a way to trigger a reload manually only if it can be done safely and without adding collection-editing functionality.

## 6. YAML data format

Use YAML as the canonical collection format. The initial schema should be intentionally small and easy to extend.

Example:

```yaml
videos:
  - id: "dQw4w9WgXcQ"
    favorite: true
    tags:
      - music

  - id: "VIDEO_ID_2"
    favorite: false
    tags:
      - electronics
      - tutorial

  - id: "VIDEO_ID_3"
    tags:
      - entertainment
```

### Fields

| Field | Type | Required | Meaning |
|---|---|---:|---|
| `videos` | list | yes | Collection entries |
| `id` | string | yes | YouTube video ID |
| `favorite` | boolean | no | Whether the user marked the video as a favourite; defaults to `false` |
| `tags` | list of strings | no | User-maintained tags; defaults to an empty list |

Use the YouTube video ID as the stable unique identifier. Reject duplicate IDs and invalid IDs with clear validation errors.

Do not store metadata that can be retrieved from YouTube in the canonical YAML unless a later requirement establishes a need for manual overrides. The initial file should remain focused on identity and personal organization.

### Shorts classification

Treat Shorts as a display classification derived from available information, not as a manually required YAML field.

Use a robust approach and document its limitations. A `/shorts/` URL is a useful signal when URLs are available, but a video ID alone does not encode whether a video is a Short. If the chosen metadata provider cannot reliably identify Shorts, represent the type as unknown rather than guessing. The schema can be extended later if the user wants an explicit override.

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

Implement metadata retrieval behind a small provider interface so the implementation can be changed independently.

Do not assume YouTube's oEmbed endpoint provides every required field. In particular, duration and reliable Shorts classification may require another source. Evaluate the available options and document trade-offs before choosing a provider.

Potential approaches include:
- YouTube oEmbed for basic title, author, and thumbnail information where available.
- YouTube Data API if the user configures an API key.
- A separately installed metadata tool/provider, only if its operational and maintenance trade-offs are documented.

Do not make live external requests in unit tests.

### Failure handling

- Metadata may be missing, private, deleted, region-restricted, or temporarily unavailable.
- A metadata failure must not remove a video from the collection.
- Show a useful fallback card using the video ID and a link to YouTube.
- Retry transient failures with bounded backoff.
- Avoid repeatedly requesting metadata on every page load.
- Respect provider rate limits and applicable service terms.

### Cache

Use a filesystem cache for derived metadata and, if appropriate, thumbnails.

- `MYTUBE_CACHE`: cache directory; default may be `./cache`.
- Cache entries should be keyed by video ID and provider/version where appropriate.
- Use atomic writes.
- Make cache expiration configurable or document the chosen policy.
- Cache corruption must not prevent the application from starting.
- Do not treat the cache as the canonical collection.
- Implemented policy: metadata entries live under `MYTUBE_CACHE/metadata/v1/<provider>/<id>.json`, use atomic writes, have a 24-hour success TTL and a 1-hour failure TTL. Thumbnails are not proxied: HTTPS thumbnail URLs from the provider are used directly and cached by the browser, avoiding re-hosting and extra bandwidth on small servers.

## 8. Backend requirements

The Go backend is responsible for:

- Loading and validating YAML.
- Watching for collection file changes.
- Retrieving and caching metadata.
- Providing a read-only HTTP API.
- Serving the built frontend or supporting a documented separate frontend deployment.

Keep configuration, collection parsing, metadata providers, caching, and HTTP handlers in distinct packages or modules.

### Initial API

The exact route names can follow implementation conventions, but provide equivalent read-only capabilities:

| Endpoint | Purpose |
|---|---|
| `GET /api/videos` | List videos, with optional search/filter/sort parameters |
| `GET /api/videos/{id}` | Retrieve one video |
| `GET /api/tags` | List available tags |
| `GET /api/health` | Health check |

Suggested list query parameters:

- `q`: search title/channel (and optionally tags).
- `favorite`: filter favourites.
- `type`: `video`, `short`, or `unknown`.
- `tag`: filter by tag.
- `sort`: `recent` or `title`.

Because the YAML schema does not initially include an added date, do not claim a true recently-added ordering. Either preserve YAML order as the default or introduce an explicit ordering field only if needed. Alphabetical title sorting is supported.

Do not create collection mutation endpoints.

## 9. Frontend requirements

The visual direction is **minimalist**. Thumbnails should be the primary focus, with restrained metadata and little visual clutter.

### Layout

- Responsive video-card grid.
- Compact navigation.
- Search field.
- Clear filters for All, Favourites, Videos, and Shorts.
- Tag filtering.
- Dark theme by default; light theme may be offered as an option.
- Comfortable desktop and mobile layouts.

### Video cards

Each card should show, when available:

- Thumbnail.
- Duration badge.
- Title.
- Channel name.
- Favourite indicator.
- Shorts indicator.

Use a consistent aspect ratio for regular videos. Shorts may use a portrait thumbnail/card treatment where suitable; do not distort thumbnails.

### Playback

Selecting a card should open a focused video view or modal with an embedded YouTube player. Provide an obvious option to open the video directly on YouTube.

Use YouTube's supported embed URL format and handle videos that disallow embedding. Do not download or proxy video streams.

### UX states

Implement explicit states for:

- Loading.
- Empty collection.
- No search/filter results.
- Metadata unavailable.
- Thumbnail unavailable.
- API/network error.

The interface must be keyboard accessible and usable with touch input. Respect reduced-motion preferences.

## 10. Deployment

Provide a Dockerfile and Docker Compose example.

Suggested deployment model:

```yaml
services:
  mytube:
    image: mytube:latest
    container_name: mytube
    restart: unless-stopped
    ports:
      - "8080:8080"
    volumes:
      - ./data:/data:ro
      - ./cache:/cache
    environment:
      MYTUBE_CONFIG: /data/videos.yaml
      MYTUBE_CACHE: /cache
```

The collection mount should be read-only. The cache mount may be writable.

The example is illustrative; adjust the image build and paths to the final implementation. Document reverse-proxy use and avoid exposing the service publicly without appropriate network controls.

Run as a non-root user in the container where practical. Make the listen address and port configurable.

## 11. Configuration and environment variables

At minimum, document:

| Variable | Purpose |
|---|---|
| `MYTUBE_CONFIG` | Path to the collection YAML file |
| `MYTUBE_CACHE` | Path to derived metadata/thumbnail cache |
| `MYTUBE_ADDR` | HTTP listen address, with a safe documented default |
| `MYTUBE_PORT` | HTTP port, if not included in `MYTUBE_ADDR` |
| `MYTUBE_STATIC_DIR` | Directory containing the built frontend (default `./web/build`) |
| `MYTUBE_YOUTUBE_API_KEY` | Optional YouTube Data API v3 key; never logged or exposed |

Never commit API keys or secrets. Include an `.env.example` only if environment configuration requires it, and ensure real `.env` files are ignored by Git.

## 12. Testing and quality

Add automated tests for:

- YAML parsing and schema validation.
- Duplicate and invalid video IDs.
- Defaults for optional fields.
- Configuration reload and invalid-reload behavior.
- Metadata provider parsing and error handling.
- Cache reads, writes, and corruption handling.
- API filtering, sorting, and response formats.
- Frontend loading, empty, error, and filter states.

Mock all external HTTP interactions. Tests must run without network access or API credentials.

Provide documented commands for:
- Installing dependencies.
- Running backend and frontend in development.
- Formatting and linting.
- Running tests.
- Building production artifacts.
- Running Docker Compose.

## 13. Suggested implementation milestones

1. **Project skeleton**
   - Set up Go backend and SvelteKit frontend.
   - Add basic build and development instructions.

2. **Collection model**
   - Define YAML schema.
   - Implement parsing, validation, and tests.

3. **Read-only API**
   - Implement list/detail/tag/health endpoints.
   - Add search and filters.

4. **Metadata provider and cache**
   - Evaluate metadata sources.
   - Implement provider interface and filesystem cache.
   - Handle unavailable metadata gracefully.

5. **Frontend**
   - Build minimalist responsive grid.
   - Add search, filters, favourites, tags, and playback view.

6. **Live reload**
   - Watch YAML changes and safely reload the collection.

7. **Deployment and documentation**
   - Add Dockerfile and Compose example.
   - Document configuration, development, testing, and deployment.

Keep each milestone runnable and tested. Do not implement future milestones prematurely if doing so complicates the current one.

## 14. Implementation decisions

These decisions resolve ambiguities in the specification above and are reflected in the code and `README.md`:

1. **Reload mechanism.** Content-hash polling at 1 s intervals with a 400 ms debounce replaces a filesystem watcher. It handles rename-based atomic saves and works on Docker bind mounts and network filesystems without adding a dependency.
2. **Provider stack.** oEmbed is always available and is the default. An optional YouTube Data API v3 provider adds duration and embeddability and falls back to oEmbed on quota or rate errors. The provider interface keeps this replaceable.
3. **Shorts classification.** The `id` field accepts a bare video ID or a YouTube URL. Only a `/shorts/` URL is treated as a reliable signal; all other entries have type `unknown`. MyTube does not guess from duration. No extra YAML field was added to keep the initial schema minimal.
4. **Thumbnails.** They are referenced by HTTPS URL and cached by the browser rather than proxied or re-hosted. Only metadata JSON is stored on disk.
5. **Sorting.** `sort=recent` preserves YAML order and is the default; there is no added date. `sort=order` is accepted as an alias. `sort=title` sorts by fetched title with the ID as fallback.
6. **Manual reload.** No reload endpoint is exposed. Change detection is automatic, and exposing a POST endpoint would add unnecessary API surface to a read-only service.
7. **Frontend delivery.** SvelteKit is built with the static adapter in SPA mode; the Go server serves `web/build` and falls back to `index.html` for client-side routes. No separate frontend deployment is required.
8. **Container user.** The image runs as UID/GID `10001`. The collection mount is read-only and the cache is a named volume by default.

## 15. Acceptance criteria for the first usable release

- The service starts with a valid YAML collection.
- Invalid YAML produces a useful error and does not crash the process unexpectedly.
- The service exposes a read-only API.
- The frontend displays the collection in a responsive minimalist grid.
- Users can search and filter by favourite, type, and tag.
- A video can be opened in an embed or directly on YouTube.
- Metadata failures do not make collection entries disappear.
- Updating the YAML file causes a safe reload without restarting the service.
- The application never modifies the YAML file or performs Git operations.
- The application can be built and run using the documented Docker workflow.
- Automated tests pass without accessing YouTube.
