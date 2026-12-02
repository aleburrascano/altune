import type { PlaybackTrack, PlaylistId } from '@shared/catalog';

export type DetailQueueSource =
  | { readonly kind: 'playlist'; readonly playlistId: PlaylistId; readonly name: string }
  | { readonly kind: 'library' }
  | { readonly kind: 'search'; readonly query: string };

export interface DetailQueueControls {
  playFromList: (
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: DetailQueueSource | null,
  ) => void;
}

export interface DetailQueue {
  useQueuePlayback: () => DetailQueueControls;
}
