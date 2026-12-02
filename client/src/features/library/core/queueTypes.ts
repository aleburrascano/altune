import type { PlaybackTrack, PlaylistId } from '@shared/catalog';

export type LibraryQueueSource =
  | { readonly kind: 'playlist'; readonly playlistId: PlaylistId; readonly name: string }
  | { readonly kind: 'library' }
  | { readonly kind: 'search'; readonly query: string };

export interface LibraryQueueControls {
  playFromList: (
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: LibraryQueueSource | null,
  ) => void;
  shuffleFromList: (tracks: readonly PlaybackTrack[], source: LibraryQueueSource | null) => void;
  addToQueue: (track: PlaybackTrack) => void;
  addToQueueMany: (tracks: readonly PlaybackTrack[]) => void;
  playNext: (track: PlaybackTrack) => void;
}

export interface LibraryQueue {
  useQueuePlayback: () => LibraryQueueControls;
}
