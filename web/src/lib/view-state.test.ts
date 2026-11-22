import { describe, expect, it } from 'vitest';
import { EMPTY_FILTERS, type Filters } from './filters';
import { deriveViewState } from './view-state';

function input(overrides: Partial<Parameters<typeof deriveViewState>[0]> = {}) {
  return {
    status: 'ready' as const,
    hasLoaded: true,
    totalCount: 3,
    visibleCount: 1,
    filters: EMPTY_FILTERS,
    ...overrides
  };
}

describe('deriveViewState', () => {
  it('shows loading before the first response', () => {
    expect(deriveViewState(input({ status: 'loading', hasLoaded: false, visibleCount: 0 }))).toBe(
      'loading'
    );
  });

  it('shows an error when the first request fails', () => {
    expect(deriveViewState(input({ status: 'error', hasLoaded: false, visibleCount: 0 }))).toBe(
      'error'
    );
  });

  it('shows an empty library when the collection has no videos', () => {
    expect(deriveViewState(input({ totalCount: 0, visibleCount: 0 }))).toBe('empty');
  });

  it('treats an unknown collection count with no active filters as empty', () => {
    expect(deriveViewState(input({ totalCount: null, visibleCount: 0 }))).toBe('empty');
  });

  it('shows no-results when filters exclude every video', () => {
    const filters: Filters = { ...EMPTY_FILTERS, q: 'nothing' };
    expect(deriveViewState(input({ filters, visibleCount: 0 }))).toBe('no-results');
  });

  it('shows the grid when videos are visible, even if a refresh failed', () => {
    expect(deriveViewState(input({ status: 'error', visibleCount: 2 }))).toBe('ready');
  });
});
