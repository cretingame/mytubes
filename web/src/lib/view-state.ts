import { hasActiveFilters, type Filters } from './filters';

export type ViewState = 'error' | 'empty' | 'no-results' | 'ready';

/**
 * Single source of truth for the page's visible state. The collection is
 * embedded in the page, so there is no loading or network-error state; a
 * malformed generated snapshot is the only error state.
 */
export function deriveViewState(input: {
  hasError: boolean;
  totalCount: number;
  visibleCount: number;
  filters: Filters;
}): ViewState {
  if (input.hasError) return 'error';
  if (input.visibleCount > 0) return 'ready';
  if (input.totalCount === 0 || !hasActiveFilters(input.filters)) return 'empty';
  return 'no-results';
}
