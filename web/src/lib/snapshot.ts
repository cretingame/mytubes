import type { VideoView } from './types';

export interface CollectionSnapshot {
  generatedAt: string;
  provider: string;
  videos: VideoView[];
  tags: string[];
}

export type SnapshotResult =
  { ok: true; snapshot: CollectionSnapshot } | { ok: false; error: string };

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function stringField(value: unknown): string {
  return typeof value === 'string' ? value : '';
}

/** Normalise one embedded video entry. The generated file is build output, but
 * it is still validated before being rendered. */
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

function parseStringArray(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter((item): item is string => typeof item === 'string');
}

/** Normalise an entire embedded snapshot without trusting its shape. */
export function parseSnapshot(value: unknown): CollectionSnapshot {
  if (!isRecord(value) || !Array.isArray(value.videos)) {
    throw new Error('Not a collection snapshot');
  }
  return {
    generatedAt: stringField(value.generatedAt),
    provider: stringField(value.provider),
    videos: value.videos.map(parseVideoView),
    tags: parseStringArray(value.tags)
  };
}

/** Validate an embedded snapshot and keep a safe, generic error for the UI. */
export function loadSnapshot(value: unknown): SnapshotResult {
  try {
    return { ok: true, snapshot: parseSnapshot(value) };
  } catch {
    return {
      ok: false,
      error: 'This page has no valid collection data. Regenerate it from videos.yaml.'
    };
  }
}
