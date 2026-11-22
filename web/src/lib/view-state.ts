import { hasActiveFilters, type Filters } from './filters';

export type LoadStatus = 'loading' | 'ready' | 'error';
export type ViewState = 'loading' | 'error' | 'empty' | 'no-results' | 'ready';

/**
 * Single source of truth for the page's visible state. Keeping this decision
 * pure makes the loading/empty/no-results/error states deterministic to test.
 */
export function deriveViewState(input: {
  status: LoadStatus;
  hasLoaded: boolean;
  totalCount: number | null;
  visibleCount: number;
  filters: Filters;
}): ViewState {
  if (input.status === 'loading' && !input.hasLoaded) return 'loading';
  if (input.status === 'error' && !input.hasLoaded) return 'error';
  if (input.visibleCount > 0) return 'ready';

  const libraryIsEmpty =
    input.totalCount === 0 ||
    (input.totalCount === null && !hasActiveFilters(input.filters) && input.visibleCount === 0);
  return libraryIsEmpty ? 'empty' : 'no-results';
}
