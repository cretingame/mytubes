import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError, fetchHealth, fetchTags, fetchVideo, fetchVideos } from './api';
import { EMPTY_FILTERS } from './filters';
import { makeVideo } from './test-fixtures';

const mockFetch = vi.fn<typeof fetch>();

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' }
  });
}

beforeEach(() => {
  mockFetch.mockReset();
  vi.stubGlobal('fetch', mockFetch);
});

describe('API client', () => {
  it('requests videos with all filters and parses the response', async () => {
    const video = makeVideo();
    mockFetch.mockResolvedValue(jsonResponse({ videos: [video], count: 1 }));

    const result = await fetchVideos({
      ...EMPTY_FILTERS,
      q: 'music',
      favorite: true,
      type: 'video',
      tag: 'music',
      sort: 'title'
    });

    expect(mockFetch).toHaveBeenCalledWith(
      '/api/videos?q=music&favorite=true&type=video&tag=music&sort=title',
      expect.objectContaining({ headers: { Accept: 'application/json' } })
    );
    expect(result.count).toBe(1);
    expect(result.videos).toEqual([video]);
  });

  it('requests /api/videos without a query when no filters are set', async () => {
    mockFetch.mockResolvedValue(jsonResponse({ videos: [], count: 0 }));
    await fetchVideos(EMPTY_FILTERS);
    expect(mockFetch.mock.calls[0][0]).toBe('/api/videos');
  });

  it('normalises incomplete or untrusted metadata', async () => {
    mockFetch.mockResolvedValue(
      jsonResponse({
        videos: [
          {
            id: 'dQw4w9WgXcQ',
            favorite: 'true',
            tags: ['ok', 12, null],
            metadata: { available: false, title: 42, embeddable: false }
          }
        ],
        count: 7
      })
    );

    const result = await fetchVideos(EMPTY_FILTERS);
    expect(result.videos[0]).toEqual({
      id: 'dQw4w9WgXcQ',
      favorite: false,
      tags: ['ok'],
      metadata: {
        available: false,
        title: '',
        channel: '',
        thumbnailUrl: '',
        durationSeconds: 0,
        durationLabel: '',
        type: 'unknown',
        watchUrl: '',
        embedUrl: '',
        embeddable: false
      }
    });
  });

  it('throws a descriptive ApiError for API error responses', async () => {
    mockFetch.mockResolvedValue(
      jsonResponse({ error: { code: 'invalid_query', message: 'Bad sort value' } }, 400)
    );

    await expect(fetchVideos(EMPTY_FILTERS)).rejects.toMatchObject({
      name: 'ApiError',
      code: 'invalid_query',
      message: 'Bad sort value',
      status: 400
    });
  });

  it('falls back to a status-based error message for non-JSON errors', async () => {
    mockFetch.mockResolvedValue(new Response('oops', { status: 503 }));
    await expect(fetchVideos(EMPTY_FILTERS)).rejects.toMatchObject({
      code: 'http_503',
      status: 503
    });
  });

  it('reports 404 from the single-video endpoint', async () => {
    mockFetch.mockResolvedValue(
      jsonResponse({ error: { code: 'not_found', message: 'No such video' } }, 404)
    );
    await expect(fetchVideo('dQw4w9WgXcQ')).rejects.toBeInstanceOf(ApiError);
    expect(mockFetch.mock.calls[0][0]).toBe('/api/videos/dQw4w9WgXcQ');
  });

  it('reports network failures without leaking internal details', async () => {
    mockFetch.mockRejectedValue(new TypeError('Failed to fetch'));
    await expect(fetchVideos(EMPTY_FILTERS)).rejects.toMatchObject({
      code: 'network_error',
      message: 'Unable to reach the server. Check that MyTube is running.'
    });
  });

  it('reports malformed success responses', async () => {
    mockFetch.mockResolvedValue(new Response('not json', { status: 200 }));
    await expect(fetchVideos(EMPTY_FILTERS)).rejects.toMatchObject({ code: 'invalid_response' });
  });

  it('forwards the abort signal and propagates aborts', async () => {
    const controller = new AbortController();
    mockFetch.mockImplementation((_input, init) => {
      expect(init?.signal).toBe(controller.signal);
      return Promise.reject(new DOMException('Aborted', 'AbortError'));
    });

    await expect(fetchVideos(EMPTY_FILTERS, controller.signal)).rejects.toMatchObject({
      name: 'AbortError'
    });
  });

  it('parses tags and health responses', async () => {
    mockFetch.mockResolvedValueOnce(jsonResponse({ tags: ['music', 'tech'] }));
    mockFetch.mockResolvedValueOnce(
      jsonResponse({
        status: 'ok',
        videos: 12,
        lastReload: '2026-11-22T10:00:00Z',
        metadataProvider: 'oembed'
      })
    );

    await expect(fetchTags()).resolves.toEqual(['music', 'tech']);
    await expect(fetchHealth()).resolves.toEqual({
      status: 'ok',
      videos: 12,
      lastReload: '2026-11-22T10:00:00Z',
      metadataProvider: 'oembed'
    });
    expect(mockFetch.mock.calls.map((call) => call[0])).toEqual(['/api/tags', '/api/health']);
  });
});
