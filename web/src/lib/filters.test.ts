import { describe, expect, it } from 'vitest';
import {
  displayTitle,
  EMPTY_FILTERS,
  filterVideos,
  filtersForPill,
  filtersFromSearchParams,
  filtersToQueryString,
  filtersToSearchParams,
  hasActiveFilters,
  pillFromFilters,
  sortVideos
} from './filters';
import { makeVideo } from './test-fixtures';

describe('query string <-> filters', () => {
  it('parses all supported parameters', () => {
    const filters = filtersFromSearchParams(
      new URLSearchParams('q=music&favorite=true&type=short&tag=chill&sort=title')
    );
    expect(filters).toEqual({
      q: 'music',
      favorite: true,
      type: 'short',
      tag: 'chill',
      sort: 'title'
    });
  });

  it('ignores invalid values and applies defaults', () => {
    expect(
      filtersFromSearchParams(
        new URLSearchParams('q=%20%20&favorite=yes&type=movie&tag=%20&sort=newest')
      )
    ).toEqual(EMPTY_FILTERS);
    expect(filtersFromSearchParams(new URLSearchParams('favorite=false')).favorite).toBe(false);
  });

  it('omits empty values and round-trips', () => {
    const filters = {
      q: '  rick  ',
      favorite: false,
      type: 'video' as const,
      tag: ' music ',
      sort: 'title' as const
    };
    const query = filtersToQueryString(filters);
    expect(query).toBe('?q=rick&favorite=false&type=video&tag=music&sort=title');
    expect(filtersFromSearchParams(new URLSearchParams(query))).toEqual({
      ...filters,
      q: 'rick',
      tag: 'music'
    });
    expect(filtersToQueryString(EMPTY_FILTERS)).toBe('');
  });

  it('keeps parameters in a stable order', () => {
    const params = filtersToSearchParams({
      ...EMPTY_FILTERS,
      q: 'a b',
      favorite: true,
      type: 'unknown',
      tag: 'x',
      sort: 'title'
    });
    expect(params.toString()).toBe('q=a+b&favorite=true&type=unknown&tag=x&sort=title');
  });
});

describe('filter pills', () => {
  it('derives the active pill from filters', () => {
    expect(pillFromFilters(EMPTY_FILTERS)).toBe('all');
    expect(pillFromFilters({ ...EMPTY_FILTERS, favorite: true })).toBe('favorites');
    expect(pillFromFilters({ ...EMPTY_FILTERS, favorite: false })).toBe('all');
    expect(pillFromFilters({ ...EMPTY_FILTERS, type: 'video' })).toBe('videos');
    expect(pillFromFilters({ ...EMPTY_FILTERS, type: 'short' })).toBe('shorts');
    expect(pillFromFilters({ ...EMPTY_FILTERS, type: 'unknown' })).toBe('unknown');
  });

  it('sets one pill without losing search, tag or sort', () => {
    const base = { ...EMPTY_FILTERS, q: 'cats', tag: 'animals', sort: 'title' as const };
    expect(filtersForPill(base, 'shorts')).toEqual({
      ...base,
      favorite: null,
      type: 'short'
    });
    expect(filtersForPill(base, 'favorites')).toEqual({
      ...base,
      favorite: true,
      type: null
    });
    expect(filtersForPill(base, 'all')).toEqual({ ...base, favorite: null, type: null });
    expect(hasActiveFilters(base)).toBe(true);
    expect(hasActiveFilters(EMPTY_FILTERS)).toBe(false);
  });
});

describe('list helpers', () => {
  const videos = [
    makeVideo('abcdefghijk', { tags: ['music'] }, { title: 'Zebra', channel: 'Zed' }),
    makeVideo('11111111111', { favorite: true }, { title: 'Alpha', type: 'short' }),
    makeVideo('22222222222', {}, { available: false, title: '', type: 'unknown' })
  ];

  it('filters by favourite, type, tag and search text', () => {
    expect(filterVideos(videos, { ...EMPTY_FILTERS, favorite: true }).map((v) => v.id)).toEqual([
      '11111111111'
    ]);
    expect(filterVideos(videos, { ...EMPTY_FILTERS, type: 'short' }).map((v) => v.id)).toEqual([
      '11111111111'
    ]);
    expect(filterVideos(videos, { ...EMPTY_FILTERS, tag: 'music' }).map((v) => v.id)).toEqual([
      'abcdefghijk'
    ]);
    expect(filterVideos(videos, { ...EMPTY_FILTERS, q: 'zed' }).map((v) => v.id)).toEqual([
      'abcdefghijk'
    ]);
    expect(filterVideos(videos, { ...EMPTY_FILTERS, q: '22222222222' }).map((v) => v.id)).toEqual([
      '22222222222'
    ]);
    expect(filterVideos(videos, EMPTY_FILTERS)).toHaveLength(3);
  });

  it('preserves API order for recent and sorts by title otherwise', () => {
    expect(sortVideos(videos, 'recent').map((v) => v.id)).toEqual([
      'abcdefghijk',
      '11111111111',
      '22222222222'
    ]);
    expect(sortVideos(videos, 'title').map((v) => v.id)).toEqual([
      '22222222222',
      '11111111111',
      'abcdefghijk'
    ]);
    expect(sortVideos(videos, 'title')).not.toBe(videos);
  });

  it('falls back to the video ID for unavailable metadata', () => {
    expect(displayTitle(videos[0])).toBe('Zebra');
    expect(displayTitle(videos[2])).toBe('22222222222');
  });
});
