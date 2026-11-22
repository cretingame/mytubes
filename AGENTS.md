# AGENTS.md

## Project instructions for OpenCode

You are working on **MyTube**, a self-hosted, read-only personal library for YouTube videos and Shorts.

Before making changes:
1. Read `PROJECT.md` completely.
2. Inspect the existing repository and follow its established conventions.
3. Prefer small, incremental changes that keep the project runnable.
4. If a requirement is ambiguous, choose the simplest implementation consistent with `PROJECT.md` and document the decision.

## Product principles

- The Git-managed YAML file is the **single source of truth** for the user's collection and manually maintained organization data.
- The website is read-only. Do not add UI or API operations that create, edit, or delete collection entries.
- Do not introduce a database unless a concrete requirement makes one necessary and the user approves the architectural change.
- YouTube hosts the videos. This application stores references and metadata; it must not download or re-host video content.
- Keep the application lightweight and suitable for self-hosting on a Raspberry Pi-class Linux server.
- Keep metadata retrieval replaceable behind a small interface. Do not couple the rest of the application to one external retrieval mechanism.
- Do not add authentication, multi-user support, sharing, analytics, or other out-of-scope features without being asked.

## Repository and configuration

- The collection is supplied as a YAML file from a Git checkout or a mounted working tree.
- The application reads the configured YAML file; it must never commit, push, pull, or otherwise mutate the user's Git repository.
- The application must not write collection changes back to YAML.
- Support a configurable path, for example `MYTUBE_CONFIG=/data/videos.yaml`.
- Validate YAML on startup and when reloading it. Report useful errors, including the relevant entry or field when possible.
- Reload configuration when the file changes. Avoid exposing partially written files: debounce filesystem events and only replace the active in-memory collection after successful parsing and validation.
- If a reload fails, keep serving the last valid collection and log the error.
- Do not silently discard unknown fields or malformed entries.

## Implementation quality

- Use clear package/module boundaries and keep functions focused.
- Handle external network failures, timeouts, rate limits, missing metadata, and malformed responses.
- Never assume YouTube metadata is always available.
- Use bounded HTTP timeouts and a sensible user-agent where required.
- Cache metadata and thumbnails on disk when appropriate. Cache files are derived data, not the source of truth.
- Make cache location configurable, for example `MYTUBE_CACHE=/cache`.
- Avoid unnecessary dependencies. Explain the reason for adding a dependency.
- Do not log secrets, credentials, or sensitive environment values.
- Keep errors actionable; do not hide failures behind empty success responses.
- Add tests for parsing, validation, reload behavior, API handlers, and metadata-provider behavior as applicable.
- Keep tests deterministic. Mock external HTTP requests; tests must not depend on live YouTube access.
- Run formatting, linting (if configured), and relevant tests after changes. Report commands run and any failures.

## API and frontend

- Keep the API read-only: expose collection and metadata retrieval only.
- Do not implement POST, PUT, PATCH, or DELETE collection mutation endpoints.
- The frontend must not contain an add-video form or collection editor.
- Keep the UI minimalist, responsive, accessible, and usable on desktop and iPhone-sized screens.
- Provide search and filters for favourites, Shorts, tags, and regular videos.
- Use semantic HTML, keyboard-accessible controls, and meaningful alt text.
- Handle loading, empty, unavailable-metadata, and error states explicitly.
- Do not make the frontend depend on undocumented backend implementation details.

## Security and operations

- Treat YAML content and metadata returned by external services as untrusted input.
- Escape user-visible text and validate YouTube IDs before constructing URLs.
- Do not render arbitrary HTML from descriptions or metadata.
- Do not expose filesystem paths or internal errors in public API responses.
- Bind to a configurable interface/port; document safe reverse-proxy deployment.
- Do not assume the service is internet-facing. Do not add permissive CORS rules by default.
- Container execution should work as a non-root user where practical.
- Persist only the configured collection mount and derived cache.

## Documentation

- Keep `PROJECT.md` aligned with the implemented behavior.
- Document environment variables, configuration schema, development commands, tests, and Docker deployment.
- If a design decision changes, update the relevant documentation in the same change.
