import type { Filters } from './filters';
import { filtersToSearchParams } from './filters';
import type { HealthResponse, VideoListResponse, VideoView } from './types';

/** Error returned by the read-only MyTube API (or by the client itself). */
export class ApiError extends Error {
  readonly code: string;
  readonly status: number | null;

  constructor(code: string, message: string, status: number | null = null) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function stringField(value: unknown): string {
  return typeof value === 'string' ? value : '';
}

/** Normalise an untrusted API payload into a VideoView. */
export function parseVideoView(value: unknown): VideoView {
  if (!isRecord(value) || typeof value.id !== 'string' || !isRecord(value.metadata)) {
    throw new Error('Not a video view');
  }

  const raw = value.metadata;
  const type = raw.type === 'video' || raw.type === 'short' ? raw.type : 'unknown';
  const duration =
    typeof raw.durationSeconds === 'number' && Number.isFinite(raw.durationSeconds)
      ? raw.durationSeconds
      : 0;

  return {
    id: value.id,
    favorite: value.favorite === true,
    tags: Array.isArray(value.tags)
      ? value.tags.filter((tag): tag is string => typeof tag === 'string')
      : [],
    metadata: {
      available: raw.available === true,
      title: stringField(raw.title),
      channel: stringField(raw.channel),
      thumbnailUrl: stringField(raw.thumbnailUrl),
      durationSeconds: duration,
      durationLabel: stringField(raw.durationLabel),
      type,
      watchUrl: stringField(raw.watchUrl),
      embedUrl: stringField(raw.embedUrl),
      embeddable: raw.embeddable === true
    }
  };
}

function parseVideoList(value: unknown): VideoListResponse {
  if (!isRecord(value) || !Array.isArray(value.videos)) {
    throw new Error('Not a video list response');
  }
  return {
    videos: value.videos.map(parseVideoView),
    count:
      typeof value.count === 'number' && Number.isFinite(value.count)
        ? value.count
        : value.videos.length
  };
}

function parseTags(value: unknown): string[] {
  if (!isRecord(value) || !Array.isArray(value.tags)) {
    throw new Error('Not a tags response');
  }
  return value.tags.filter((tag): tag is string => typeof tag === 'string');
}

function parseHealth(value: unknown): HealthResponse {
  if (!isRecord(value) || typeof value.status !== 'string' || typeof value.videos !== 'number') {
    throw new Error('Not a health response');
  }
  return {
    status: value.status,
    videos: value.videos,
    lastReload: stringField(value.lastReload),
    metadataProvider: stringField(value.metadataProvider)
  };
}

function isAbort(error: unknown): boolean {
  return error instanceof Error && error.name === 'AbortError';
}

async function errorFromResponse(response: Response): Promise<ApiError> {
  let code = `http_${response.status}`;
  let message = `Request failed (${response.status})`;
  try {
    const body: unknown = await response.json();
    if (isRecord(body) && isRecord(body.error)) {
      if (typeof body.error.code === 'string' && body.error.code) code = body.error.code;
      if (typeof body.error.message === 'string' && body.error.message)
        message = body.error.message;
    }
  } catch {
    // An error body without JSON is still an error; keep the status-based message.
  }
  return new ApiError(code, message, response.status);
}

async function request<T>(
  path: string,
  signal: AbortSignal | undefined,
  parse: (body: unknown) => T
): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, { signal, headers: { Accept: 'application/json' } });
  } catch (error) {
    if (isAbort(error) || signal?.aborted) throw error;
    throw new ApiError(
      'network_error',
      'Unable to reach the server. Check that MyTube is running.'
    );
  }

  if (!response.ok) throw await errorFromResponse(response);

  let body: unknown;
  try {
    body = await response.json();
  } catch {
    throw new ApiError('invalid_response', 'The server returned an invalid response.');
  }

  try {
    return parse(body);
  } catch {
    throw new ApiError('invalid_response', 'The server returned an unexpected response.');
  }
}

/** GET /api/videos with the current filters. */
export function fetchVideos(filters: Filters, signal?: AbortSignal): Promise<VideoListResponse> {
  const query = filtersToSearchParams(filters).toString();
  return request(query ? `/api/videos?${query}` : '/api/videos', signal, parseVideoList);
}

/** GET /api/videos/{id}. */
export function fetchVideo(id: string, signal?: AbortSignal): Promise<VideoView> {
  return request(`/api/videos/${encodeURIComponent(id)}`, signal, parseVideoView);
}

/** GET /api/tags. */
export function fetchTags(signal?: AbortSignal): Promise<string[]> {
  return request('/api/tags', signal, parseTags);
}

/** GET /api/health. Used only to distinguish an empty library from no matches. */
export function fetchHealth(signal?: AbortSignal): Promise<HealthResponse> {
  return request('/api/health', signal, parseHealth);
}
