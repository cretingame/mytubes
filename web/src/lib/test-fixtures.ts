import type { VideoMetadata, VideoView } from './types';

export function makeMetadata(overrides: Partial<VideoMetadata> = {}): VideoMetadata {
  return {
    available: true,
    title: 'A video',
    channel: 'A channel',
    thumbnailUrl: 'https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg',
    durationSeconds: 212,
    durationLabel: '3:32',
    type: 'video',
    watchUrl: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
    embedUrl: 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ',
    embeddable: true,
    ...overrides
  };
}

export function makeVideo(
  id = 'dQw4w9WgXcQ',
  overrides: Partial<VideoView> = {},
  metadata: Partial<VideoMetadata> = {}
): VideoView {
  return {
    id,
    favorite: false,
    tags: [],
    metadata: makeMetadata({
      watchUrl: `https://www.youtube.com/watch?v=${id}`,
      embedUrl: `https://www.youtube-nocookie.com/embed/${id}`,
      ...metadata
    }),
    ...overrides
  };
}
