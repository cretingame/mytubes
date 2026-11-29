import { describe, expect, it } from 'vitest';
import { EMPTY_FILTERS } from './filters';
import { filtersFromHash, hashForFilters } from './hash-filters';

describe('filtersFromHash', () => {
  it('parses a full filter hash', () => {
    expect(filtersFromHash('#q=music&favorite=true&type=short&tag=tech&sort=title')).toEqual({
      q: 'music',
      favorite: true,
      type: 'short',
      tag: 'tech',
      sort: 'title'
    });
  });

  it('treats an empty or invalid hash as no filters', () => {
    expect(filtersFromHash('')).toEqual(EMPTY_FILTERS);
    expect(filtersFromHash('#sort=unknown&favorite=maybe')).toEqual(EMPTY_FILTERS);
  });
});

describe('hashForFilters', () => {
  it('omits empty filters and encodes values', () => {
    expect(hashForFilters(EMPTY_FILTERS)).toBe('');
    expect(hashForFilters({ ...EMPTY_FILTERS, q: 'hello world', type: 'video' })).toBe(
      '#q=hello+world&type=video'
    );
  });
});
