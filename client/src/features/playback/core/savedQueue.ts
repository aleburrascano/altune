import type { PlaybackTrack, TrackId } from '@shared/catalog';

import type { QueueSource, RepeatMode } from '@features/playback/core/queueTypes';

export interface SavedQueueTrack {
  id: TrackId;
  title: string;
  artist: string;
  artworkUrl: string | null;
  durationSeconds: number | null;
  acquisitionStatus: string;
}

export interface LibraryTrack {
  id: string;
  acquisitionStatus: string;
  playback: PlaybackTrack;
}

export interface SavedQueue {
  trackIds: readonly TrackId[];
  currentIndex: number;
  positionMs: number;
  shuffled: boolean;
  repeatMode: string;
  source: QueueSource | null;
  naturalOrder: readonly TrackId[];
  currentTrack?: SavedQueueTrack;
}

export interface QueueToSave {
  trackIds: readonly TrackId[];
  naturalOrder: readonly TrackId[];
  currentIndex: number;
  positionMs: number;
  shuffled: boolean;
  repeatMode: RepeatMode;
  source: QueueSource | null;
}

export function asRepeatMode(value: unknown): RepeatMode | null {
  return value === 'off' || value === 'all' || value === 'one' ? value : null;
}
