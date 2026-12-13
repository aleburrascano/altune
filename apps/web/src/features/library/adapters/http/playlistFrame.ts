import type { PlaylistEvent, PlaylistFrame } from '@features/library/core/liveEvents';

type Fields = PlaylistFrame['data'];

function textOf(value: unknown): string | null {
  return typeof value === 'string' && value !== '' ? value : null;
}

function textsOf(value: unknown): readonly string[] | null {
  if (!Array.isArray(value)) return null;
  const texts: string[] = [];
  for (const item of value) {
    if (typeof item !== 'string') return null;
    texts.push(item);
  }
  return texts;
}

function deletion(fields: Fields): PlaylistEvent | null {
  const playlistId = textOf(fields.playlist_id);
  return playlistId === null ? null : { kind: 'deleted', playlistId };
}

function naming(fields: Fields, kind: 'created' | 'renamed'): PlaylistEvent | null {
  const playlistId = textOf(fields.playlist_id);
  const name = textOf(fields.name);
  return playlistId === null || name === null ? null : { kind, playlistId, name };
}

function oneTrack(fields: Fields, kind: 'added' | 'removed'): PlaylistEvent | null {
  const playlistId = textOf(fields.playlist_id);
  const trackId = textOf(fields.track_id);
  return playlistId === null || trackId === null ? null : { kind, playlistId, trackIds: [trackId] };
}

function manyTracks(fields: Fields, kind: 'added' | 'removed' | 'reordered'): PlaylistEvent | null {
  const playlistId = textOf(fields.playlist_id);
  const trackIds = textsOf(fields.track_ids);
  return playlistId === null || trackIds === null ? null : { kind, playlistId, trackIds };
}

export function playlistEventOf(frame: PlaylistFrame): PlaylistEvent | null {
  switch (frame.event) {
    case 'playlist_deleted':
      return deletion(frame.data);
    case 'playlist_created':
      return naming(frame.data, 'created');
    case 'playlist_renamed':
      return naming(frame.data, 'renamed');
    case 'track_added_to_playlist':
      return oneTrack(frame.data, 'added');
    case 'track_removed_from_playlist':
      return oneTrack(frame.data, 'removed');
    case 'tracks_added_to_playlist':
      return manyTracks(frame.data, 'added');
    case 'tracks_removed_from_playlist':
      return manyTracks(frame.data, 'removed');
    case 'playlist_reordered':
      return manyTracks(frame.data, 'reordered');
    default:
      return null;
  }
}
