import type { VideoType, VideoView } from './types';

export type SortOption = 'recent' | 'title';
export type Pill = 'all' | 'favorites' | 'videos' | 'shorts' | 'unknown';

export interface Filters {
  q: string;
  favorite: boolean | null;
  type: VideoType | null;
  tag: string;
  sort: SortOption;
}

export const EMPTY_FILTERS: Filters = {
  q: '',
  favorite: null,
  type: null,
  tag: '',
  sort: 'recent'
};

export const PILLS: ReadonlyArray<{ key: Pill; label: string }> = [
  { key: 'all', label: 'All' },
  { key: 'favorites', label: 'Favourites' },
  { key: 'videos', label: 'Videos' },
  { key: 'shorts', label: 'Shorts' },
  { key: 'unknown', label: 'Other' }
];

function parseType(value: string | null): VideoType | null {
  return value === 'video' || value === 'short' || value === 'unknown' ? value : null;
}

/** URL query string -> filter state. Unknown/invalid values are ignored. */
export function filtersFromSearchParams(params: URLSearchParams): Filters {
  const favorite = params.get('favorite');
  return {
    q: (params.get('q') ?? '').trim(),
    favorite: favorite === 'true' ? true : favorite === 'false' ? false : null,
    type: parseType(params.get('type')),
    tag: (params.get('tag') ?? '').trim(),
    sort: params.get('sort') === 'title' ? 'title' : 'recent'
  };
}

/** Filter state -> URL query string. Empty values are omitted. */
export function filtersToSearchParams(filters: Filters): URLSearchParams {
  const params = new URLSearchParams();
  const q = filters.q.trim();
  const tag = filters.tag.trim();
  if (q) params.set('q', q);
  if (filters.favorite !== null) params.set('favorite', String(filters.favorite));
  if (filters.type) params.set('type', filters.type);
  if (tag) params.set('tag', tag);
  if (filters.sort === 'title') params.set('sort', 'title');
  return params;
}

export function filtersToQueryString(filters: Filters): string {
  const query = filtersToSearchParams(filters).toString();
  return query ? `?${query}` : '';
}

export function hasActiveFilters(filters: Filters): boolean {
  return Boolean(
    filters.q.trim() || filters.tag.trim() || filters.type || filters.favorite !== null
  );
}

/** Derive the selected pill from the URL filter state. */
export function pillFromFilters(filters: Filters): Pill {
  if (filters.type === 'video' && filters.favorite === null) return 'videos';
  if (filters.type === 'short' && filters.favorite === null) return 'shorts';
  if (filters.type === 'unknown' && filters.favorite === null) return 'unknown';
  if (filters.favorite === true && filters.type === null) return 'favorites';
  return 'all';
}

/** Apply a pill choice while preserving search, tag and sort. */
export function filtersForPill(filters: Filters, pill: Pill): Filters {
  switch (pill) {
    case 'favorites':
      return { ...filters, favorite: true, type: null };
    case 'videos':
      return { ...filters, favorite: null, type: 'video' };
    case 'shorts':
      return { ...filters, favorite: null, type: 'short' };
    case 'unknown':
      return { ...filters, favorite: null, type: 'unknown' };
    case 'all':
      return { ...filters, favorite: null, type: null };
  }
}

/** Fall back to the stable video ID when metadata is unavailable. */
export function displayTitle(video: VideoView): string {
  const title = video.metadata.title.trim();
  return video.metadata.available && title ? title : video.id;
}

/** Client-side filtering used to keep the visible list consistent while requests are in flight. */
export function filterVideos(videos: readonly VideoView[], filters: Filters): VideoView[] {
  const q = filters.q.trim().toLowerCase();
  const tag = filters.tag.trim();

  return videos.filter((video) => {
    if (filters.favorite !== null && video.favorite !== filters.favorite) return false;
    if (filters.type && video.metadata.type !== filters.type) return false;
    if (tag && !video.tags.includes(tag)) return false;
    if (!q) return true;

    const haystack = [video.id, video.metadata.title, video.metadata.channel, ...video.tags]
      .join(' ')
      .toLowerCase();
    return haystack.includes(q);
  });
}

/** `recent` preserves the YAML order supplied by the API; `title` sorts alphabetically. */
export function sortVideos(videos: readonly VideoView[], sort: SortOption): VideoView[] {
  const copy = [...videos];
  if (sort === 'recent') return copy;
  return copy.sort((a, b) =>
    displayTitle(a).localeCompare(displayTitle(b), undefined, {
      sensitivity: 'base',
      numeric: true
    })
  );
}
