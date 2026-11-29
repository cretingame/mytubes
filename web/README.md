# MyTube web frontend

Plain Vite + Svelte 5 frontend built as a single self-contained `index.html`.
There is no SvelteKit router and no API: the collection snapshot is imported and
inlined at build time by `vite-plugin-singlefile`.

## Commands

Run these from `web/`:

```sh
npm install                 # install dependencies (commit package-lock.json)
npm run dev                 # Vite dev server; requires a generated snapshot
npm run check               # svelte-check
npm test                    # Vitest unit tests (no live network)
npm run build               # production build -> build/index.html
npm run verify:single-file  # assert the build has no external assets or API calls
npm run preview             # locally preview the production build
npm run format              # format with Prettier
npm run lint                # check formatting with Prettier
```

Generate `src/lib/generated/collection.json` with `make generate` from the
repository root before `dev`, `check` or `build`. `make build` does this
automatically.

## How the single file is produced

`vite-plugin-singlefile` inlines the compiled Svelte bundle and Tailwind CSS
into `index.html`. A post-build check fails if any external script, stylesheet,
modulepreload link or `/api/` reference remains. The output directory contains
only `index.html`, which can be uploaded to a static host or opened from disk.

## Notes

- Filters (search, favourites, type, tag, sort) are stored in the URL fragment,
  so filtered views can be bookmarked from both HTTP and `file://` pages.
- Theme choice is stored in `localStorage`; the OS colour scheme is used only as
  the initial default when no choice has been stored.
- YouTube embeds may be rejected when the page is opened directly from disk. The
  modal explains this and keeps the direct YouTube link available.
- Tests live next to pure helpers and components. They mock no network because
  there is no runtime data fetching; generated snapshots are validated by pure
  functions in `src/lib/snapshot.ts`.
