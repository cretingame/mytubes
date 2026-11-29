import { describe, expect, it } from 'vitest';
import { loadSnapshot, parseSnapshot } from './snapshot';
import { makeVideo } from './test-fixtures';

describe('parseSnapshot', () => {
  it('preserves a valid embedded collection', () => {
    const video = makeVideo();
    const result = parseSnapshot({
      generatedAt: '2026-11-29T12:00:00Z',
      provider: 'oembed',
      videos: [video],
      tags: ['music']
    });

    expect(result.videos).toEqual([video]);
    expect(result.tags).toEqual(['music']);
    expect(result.provider).toBe('oembed');
  });

  it('normalises incomplete or untrusted metadata', () => {
    const result = parseSnapshot({
      videos: [
        {
          id: 'dQw4w9WgXcQ',
          favorite: 'true',
          tags: ['ok', 12, null],
          metadata: { available: false, title: 42, embeddable: false }
        }
      ]
    });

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
    expect(result.tags).toEqual([]);
  });
});

describe('loadSnapshot', () => {
  it('returns a generic error for malformed data', () => {
    const result = loadSnapshot({ videos: 'not-an-array' });
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain('Regenerate it from videos.yaml');
    }
  });
});
