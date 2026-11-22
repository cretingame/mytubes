export type VideoType = 'video' | 'short' | 'unknown';

export interface VideoMetadata {
  available: boolean;
  title: string;
  channel: string;
  thumbnailUrl: string;
  durationSeconds: number;
  durationLabel: string;
  type: VideoType;
  watchUrl: string;
  embedUrl: string;
  embeddable: boolean;
}

export interface VideoView {
  id: string;
  favorite: boolean;
  tags: string[];
  metadata: VideoMetadata;
}

export interface VideoListResponse {
  videos: VideoView[];
  count: number;
}

export interface TagsResponse {
  tags: string[];
}

export interface HealthResponse {
  status: string;
  videos: number;
  lastReload: string;
  metadataProvider: string;
}
