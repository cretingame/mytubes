import type { VideoView } from './types';

/** YouTube IDs are exactly 11 URL-safe characters. */
export const YOUTUBE_ID_PATTERN = /^[A-Za-z0-9_-]{11}$/;

export function isValidYouTubeId(id: string): boolean {
  return YOUTUBE_ID_PATTERN.test(id);
}

export interface VideoUrls {
  watchUrl: string | null;
  embedUrl: string | null;
}

/** Only allow http(s) or same-origin root-relative thumbnail URLs. */
export function safeThumbnailUrl(url: string): string | null {
  const value = url.trim();
  if (!value) return null;
  if (value.startsWith('/') && !value.startsWith('//')) return value;
  try {
    const parsed = new URL(value);
    return parsed.protocol === 'https:' || parsed.protocol === 'http:' ? parsed.href : null;
  } catch {
    return null;
  }
}

function isTrustedWatchUrl(url: string, id: string): boolean {
  try {
    const parsed = new URL(url);
    return (
      parsed.protocol === 'https:' &&
      ['www.youtube.com', 'youtube.com', 'm.youtube.com'].includes(parsed.hostname) &&
      parsed.pathname === '/watch' &&
      parsed.searchParams.get('v') === id
    );
  } catch {
    return false;
  }
}

function isTrustedEmbedUrl(url: string, id: string): boolean {
  try {
    const parsed = new URL(url);
    return (
      parsed.protocol === 'https:' &&
      parsed.hostname === 'www.youtube-nocookie.com' &&
      parsed.pathname === `/embed/${id}`
    );
  } catch {
    return false;
  }
}

/**
 * Use the API-provided URLs when they are valid for this video ID. Otherwise
 * fall back to canonical YouTube URLs built from the validated ID, and never
 * render a link at all for an invalid ID.
 */
export function safeVideoUrls(video: VideoView): VideoUrls {
  if (!isValidYouTubeId(video.id)) return { watchUrl: null, embedUrl: null };

  return {
    watchUrl: isTrustedWatchUrl(video.metadata.watchUrl, video.id)
      ? video.metadata.watchUrl
      : `https://www.youtube.com/watch?v=${video.id}`,
    embedUrl: isTrustedEmbedUrl(video.metadata.embedUrl, video.id)
      ? video.metadata.embedUrl
      : `https://www.youtube-nocookie.com/embed/${video.id}`
  };
}
