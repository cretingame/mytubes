# AGENTS.md

## Project instructions for OpenCode

You are working on **MyTube**, a read-only personal library for YouTube videos and Shorts delivered as one static HTML page.

Before making changes:
1. Read `PROJECT.md` completely.
2. Inspect the existing repository and follow its established conventions.
3. Prefer small, incremental changes that keep the project runnable.
4. If a requirement is ambiguous, choose the simplest implementation consistent with `PROJECT.md` and document the decision.

## Product principles

- The Git-managed YAML file is the **single source of truth** for the user's collection and manually maintained organization data.
- The website is read-only. It must not create, edit, or delete collection entries.
- Do not introduce a database unless a concrete requirement makes one necessary and the user approves the architectural change.
- YouTube hosts the videos. This application stores references and metadata; it must not download or re-host video content.
- Keep the project lightweight and suitable for generation on a Raspberry Pi-class Linux server.
- Keep metadata retrieval replaceable behind a small interface. Do not couple the generator to one external retrieval mechanism.
- Do not add authentication, multi-user support, sharing, analytics, or other out-of-scope features without being asked.

## Repository and configuration

- The collection is supplied as a YAML file from a Git checkout or a mounted working tree.
- The generator reads the configured YAML file; it must never commit, push, pull, or otherwise mutate the user's Git repository.
- The generator must not write collection changes back to YAML.
- Support a configurable path, for example `MYTUBE_CONFIG=/data/videos.yaml`.
- Validate YAML during generation and report useful errors, including the relevant entry or field when possible.
- Write the derived snapshot atomically. A failed generation must leave the previous snapshot untouched.
- Do not silently discard unknown fields or malformed entries.
- The finished page does not read YAML or watch for changes. YAML updates require regeneration and a rebuild.

## Implementation quality

- Use clear package/module boundaries and keep functions focused.
- Handle external network failures, timeouts, rate limits, missing metadata, and malformed responses.
- Never assume YouTube metadata is always available.
- Use bounded HTTP timeouts and a sensible user-agent where required.
- Cache metadata on disk during generation. Cache files are derived data, not the source of truth.
- Make cache location configurable, for example `MYTUBE_CACHE=/cache`.
- Avoid unnecessary dependencies. Explain the reason for adding a dependency.
- Do not log secrets, credentials, or sensitive environment values.
- Keep errors actionable; do not hide failures behind empty success responses.
- Add tests for parsing, validation, generation, snapshot normalization, and metadata-provider behavior as applicable.
- Keep tests deterministic. Mock external HTTP requests; tests must not depend on live YouTube access.
- Run formatting, linting (if configured), and relevant tests after changes. Report commands run and any failures.

## Output and frontend

- The production output must be one self-contained `index.html` with inline CSS, JavaScript and collection data.
- Do not add a runtime HTTP API or server-side endpoints. The page must make no `/api/*` requests.
- Keep the frontend read-only; it must not contain an add-video form or collection editor.
- Keep the UI minimalist, responsive, accessible, and usable on desktop and iPhone-sized screens.
- Provide search and filters for favourites, Shorts, tags, and regular videos.
- Use semantic HTML, keyboard-accessible controls, and meaningful alt text.
- Handle empty, unavailable-metadata, invalid-snapshot, and embed-unavailable states explicitly.
- Keep filter state in the URL fragment so the same file works from static hosting and `file://`.

## Security and operations

- Treat YAML content and metadata returned by external services as untrusted input.
- Escape user-visible text and validate YouTube IDs before constructing URLs.
- Do not render arbitrary HTML from descriptions or metadata.
- Never write API keys, filesystem paths, or internal errors into the generated page.
- Document static hosting and direct file opening. No runtime CORS rules or bind address are needed.
- Note that YouTube embeds may be rejected from `file://`; keep a direct YouTube link available.
- Container execution should work as a non-root user where practical.
- The YAML collection is a build-time input; the finished image persists no collection or cache data.

## Documentation

- Keep `PROJECT.md` aligned with the implemented behavior.
- Document environment variables, configuration schema, development commands, tests, and Docker deployment.
- If a design decision changes, update the relevant documentation in the same change.
