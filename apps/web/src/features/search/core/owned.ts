import type { Hit } from '@features/search/core/hit';
import type { PlayTrack } from '@features/search/ports/searchPorts';

export type SaveState = 'add' | 'saving' | 'ready' | 'failed' | 'unknown';

export function saveStateOf(hit: Hit): SaveState {
  switch (hit.ownedStatus) {
    case null:
      return 'add';
    case 'pending':
      return 'saving';
    case 'ready':
      return 'ready';
    case 'failed':
      return 'failed';
    case 'unknown':
      return 'unknown';
  }
}

export function saveText(state: SaveState): string {
  switch (state) {
    case 'add':
      return 'Save';
    case 'saving':
      return 'Saving…';
    case 'ready':
      return 'Saved';
    case 'failed':
      return 'Retry';
    case 'unknown':
      return 'In library';
  }
}

export function saveLabel(state: SaveState, title: string): string {
  switch (state) {
    case 'add':
      return `Save ${title} to your library`;
    case 'saving':
      return `${title} is downloading`;
    case 'ready':
      return `${title} is in your library`;
    case 'failed':
      return `Retry saving ${title}`;
    case 'unknown':
      return `${title} is in your library`;
  }
}

export function saveActionable(state: SaveState): boolean {
  return state === 'add' || state === 'failed';
}

function isAcquiring(hit: Hit): boolean {
  return hit.ownedStatus === 'pending';
}

export function anyAcquiring(hits: readonly Hit[]): boolean {
  return hits.some(isAcquiring);
}

export function playableOf(hit: Hit): PlayTrack | null {
  if (hit.ownedStatus !== 'ready' || hit.ownedTrackId === null) return null;
  return {
    trackId: hit.ownedTrackId,
    title: hit.title,
    artist: hit.subtitle,
    artworkUrl: hit.imageUrl,
    durationSeconds: hit.durationSeconds,
  };
}

export function playableTracks(hits: readonly Hit[]): readonly PlayTrack[] {
  return hits.map(playableOf).filter((track) => track !== null);
}

export function libraryCountText(hit: Hit): string | null {
  if (hit.kind === 'track' || hit.ownedCount === null || hit.ownedCount === 0) return null;
  if (hit.trackCount !== null && hit.trackCount > 0) {
    return `${String(hit.ownedCount)} of ${String(hit.trackCount)} in your library`;
  }
  return `${String(hit.ownedCount)} in your library`;
}
