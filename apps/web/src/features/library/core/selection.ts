import type { LibraryTrack } from '@features/library/core/types';

const NOTHING_SELECTED: readonly string[] = [];

export function selectedTracks(
  ids: readonly string[],
  tracks: readonly LibraryTrack[],
): readonly LibraryTrack[] {
  const chosen = new Set(ids);
  return tracks.filter((track) => chosen.has(track.id));
}

export function toggled(ids: readonly string[], id: string): readonly string[] {
  return ids.includes(id) ? ids.filter((other) => other !== id) : [...ids, id];
}

export function allSelected(ids: readonly string[], tracks: readonly LibraryTrack[]): boolean {
  return tracks.length > 0 && selectedTracks(ids, tracks).length === tracks.length;
}

export function allToggled(
  ids: readonly string[],
  tracks: readonly LibraryTrack[],
): readonly string[] {
  return allSelected(ids, tracks) ? NOTHING_SELECTED : tracks.map((track) => track.id);
}
