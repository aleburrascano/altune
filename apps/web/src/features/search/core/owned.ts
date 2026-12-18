import type { Hit } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import type { AcquisitionStatus } from '@shared/ui';

export interface PlayOrigin {
  readonly searchId?: string;
  readonly resultSignature?: string;
}

export interface PlayTrack extends PlayOrigin {
  readonly trackId: string;
  readonly title: string;
  readonly artist: string | null;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
}

export interface LibraryTrack {
  readonly id: string;
  readonly title: string;
  readonly artist: string;
  readonly album: string | null;
  readonly durationSeconds: number | null;
  readonly status: AcquisitionStatus;
}

export interface LibraryTrackPage {
  readonly items: readonly LibraryTrack[];
  readonly total: number;
  readonly hasMore: boolean;
}

export interface SavedTrack {
  readonly id: string;
  readonly status: AcquisitionStatus;
}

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
      return strings.search.save.add.action;
    case 'saving':
      return strings.search.save.saving.status;
    case 'ready':
      return strings.search.save.saved.status;
    case 'failed':
      return strings.search.save.retry.action;
    case 'unknown':
      return strings.library.track.ready.status;
  }
}

export function saveLabel(state: SaveState, title: string): string {
  switch (state) {
    case 'add':
      return strings.search.save.add.label({ title });
    case 'saving':
      return strings.search.save.saving.label({ title });
    case 'ready':
      return strings.search.save.saved.label({ title });
    case 'failed':
      return strings.search.save.retry.label({ title });
    case 'unknown':
      return strings.search.save.saved.label({ title });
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

export function collapsedText(hit: Hit): string | null {
  if (hit.collapsedArtists === 0) return null;
  return strings.search.collapsed.count.body({ count: hit.collapsedArtists });
}

export function libraryCountText(hit: Hit): string | null {
  if (hit.kind === 'track' || hit.ownedCount === null || hit.ownedCount === 0) return null;
  if (hit.trackCount !== null && hit.trackCount > 0) {
    return strings.search.owned.partial.body({ owned: hit.ownedCount, total: hit.trackCount });
  }
  return strings.search.owned.count.body({ count: hit.ownedCount });
}
