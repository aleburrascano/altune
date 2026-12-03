import { parsePlaylistId, parseTrackId, type PlaylistId, type TrackId } from '@shared/catalog';

export function asTrackIdOrNull(value: unknown): TrackId | null {
  if (typeof value !== 'string') return null;
  const parsed = parseTrackId(value);
  return parsed.ok ? parsed.value : null;
}

export function asTrackIdsOrNull(value: unknown): TrackId[] | null {
  if (!Array.isArray(value)) return null;
  const ids: TrackId[] = [];
  for (const item of value) {
    const id = asTrackIdOrNull(item);
    if (id !== null) ids.push(id);
  }
  return ids;
}

export function asPlaylistIdOrNull(value: unknown): PlaylistId | null {
  if (typeof value !== 'string') return null;
  const parsed = parsePlaylistId(value);
  return parsed.ok ? parsed.value : null;
}
