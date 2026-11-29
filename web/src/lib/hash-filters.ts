import { filtersFromSearchParams, filtersToSearchParams, type Filters } from './filters';

/** Filter state lives in the URL fragment so the same page works from a static
 * host and from a locally opened file without server-side rewrites. */
export function filtersFromHash(hash: string): Filters {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash;
  return filtersFromSearchParams(new URLSearchParams(raw));
}

export function hashForFilters(filters: Filters): string {
  const query = filtersToSearchParams(filters).toString();
  return query ? `#${query}` : '';
}

export function locationWithoutHash(): string {
  if (typeof window === 'undefined') return '';
  return `${window.location.pathname}${window.location.search}`;
}
