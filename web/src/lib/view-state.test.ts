import { describe, expect, it } from 'vitest';
import { EMPTY_FILTERS, type Filters } from './filters';
import { deriveViewState } from './view-state';

function input(overrides: Partial<Parameters<typeof deriveViewState>[0]> = {}) {
  return {
    hasError: false,
    totalCount: 3,
    visibleCount: 1,
    filters: EMPTY_FILTERS,
    ...overrides
  };
}

describe('deriveViewState', () => {
  it('shows an error when the embedded snapshot is invalid', () => {
    expect(deriveViewState(input({ hasError: true, visibleCount: 2 }))).toBe('error');
  });

  it('shows an empty library when the collection has no videos', () => {
    expect(deriveViewState(input({ totalCount: 0, visibleCount: 0 }))).toBe('empty');
  });

  it('shows an empty library when no filters are active and nothing is visible', () => {
    expect(deriveViewState(input({ visibleCount: 0 }))).toBe('empty');
  });

  it('shows no-results when filters exclude every video', () => {
    const filters: Filters = { ...EMPTY_FILTERS, q: 'nothing' };
    expect(deriveViewState(input({ filters, visibleCount: 0 }))).toBe('no-results');
  });

  it('shows the grid when videos are visible', () => {
    expect(deriveViewState(input({ visibleCount: 2 }))).toBe('ready');
  });
});
