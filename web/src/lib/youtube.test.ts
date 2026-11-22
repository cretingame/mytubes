import { describe, expect, it } from 'vitest';
import { makeVideo } from './test-fixtures';
import { isValidYouTubeId, safeThumbnailUrl, safeVideoUrls } from './youtube';

describe('YouTube IDs and URLs', () => {
  it('accepts only 11-character YouTube IDs', () => {
    expect(isValidYouTubeId('dQw4w9WgXcQ')).toBe(true);
    expect(isValidYouTubeId('abc-123_XYZ')).toBe(true);
    expect(isValidYouTubeId('short')).toBe(false);
    expect(isValidYouTubeId('dQw4w9WgXcQ!')).toBe(false);
    expect(isValidYouTubeId('')).toBe(false);
  });

  it('uses API-provided canonical URLs', () => {
    const video = makeVideo();
    expect(safeVideoUrls(video)).toEqual({
      watchUrl: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
      embedUrl: 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ'
    });
  });

  it('replaces unsafe or mismatched URLs with canonical URLs built from the ID', () => {
    const video = makeVideo(
      'dQw4w9WgXcQ',
      {},
      {
        watchUrl: 'javascript:alert(1)',
        embedUrl: 'https://evil.example/embed/dQw4w9WgXcQ'
      }
    );
    expect(safeVideoUrls(video)).toEqual({
      watchUrl: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
      embedUrl: 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ'
    });

    const mismatched = makeVideo(
      'dQw4w9WgXcQ',
      {},
      {
        watchUrl: 'https://www.youtube.com/watch?v=AAAAAAAAAAA',
        embedUrl: 'https://www.youtube-nocookie.com/embed/BBBBBBBBBBB'
      }
    );
    expect(safeVideoUrls(mismatched).watchUrl).toBe('https://www.youtube.com/watch?v=dQw4w9WgXcQ');
  });

  it('allows only safe thumbnail URLs', () => {
    expect(safeThumbnailUrl('https://i.ytimg.com/vi/x/hqdefault.jpg')).toBe(
      'https://i.ytimg.com/vi/x/hqdefault.jpg'
    );
    expect(safeThumbnailUrl('/api/thumbnails/x.jpg')).toBe('/api/thumbnails/x.jpg');
    expect(safeThumbnailUrl('javascript:alert(1)')).toBeNull();
    expect(safeThumbnailUrl('//evil.example/x.jpg')).toBeNull();
    expect(safeThumbnailUrl('')).toBeNull();
  });

  it('never produces links for an invalid ID', () => {
    const video = makeVideo(
      'bad-id',
      {},
      {
        watchUrl: 'https://www.youtube.com/watch?v=bad-id',
        embedUrl: 'https://www.youtube-nocookie.com/embed/bad-id'
      }
    );
    expect(safeVideoUrls(video)).toEqual({ watchUrl: null, embedUrl: null });
    expect(isValidYouTubeId(video.id)).toBe(false);
  });
});
