# MyTube web frontend

SvelteKit SPA (adapter-static, `fallback: index.html`) with Tailwind CSS. The UI is
read-only: it only calls the documented MyTube GET API (`/api/videos`, `/api/tags`,
`/api/health`). All API requests use relative paths, so the Go server can serve both
the API and this frontend from one origin.

## Commands

Run these from `web/`:

```sh
npm install          # install dependencies (commit package-lock.json)
npm run dev          # Vite dev server; proxies /api to http://localhost:8080
npm run check        # svelte-kit sync + svelte-check
npm test             # Vitest unit tests (mocked fetch, no live network)
npm run build        # production build -> web/build/
npm run preview      # locally preview the production build
npm run format       # format with Prettier
npm run lint         # check formatting with Prettier
```

## How the Go server serves this build

`npm run build` produces `web/build/index.html` plus hashed assets. The Go server
serves those files statically and returns `index.html` for any unknown client path,
because client-side routing is used (prerendering and SSR are disabled). No separate
frontend host, CORS configuration or API base URL is required.

## Notes

- Filters (search, favourites, type, tag, sort) are stored in the URL query string,
  so filtered views can be bookmarked and shared.
- Theme choice is stored in `localStorage`; the OS colour scheme is used only as the
  initial default when no choice has been stored.
- Tests live next to pure helpers and components and mock `fetch`; view state is
  covered by `src/lib/view-state.test.ts`, and DOM behaviour by component tests.
- SvelteKit 2 is intentionally used with `svelte.config.js`. SvelteKit 3 removes that
  config file (and `$lib`/tsconfig conventions), so migrating is a separate change.
  `npm audit --omit=dev` reports zero vulnerabilities: the reported advisories are
  dev-tooling only and concern SSR/remote-function/prerender features this SPA does
  not use.
