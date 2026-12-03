import type { PlaybackTrack, TrackId } from '@shared/catalog';

import type { QueueSource, RepeatMode } from '@features/player/core/queueTypes';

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
  trackIds: TrackId[];
  currentIndex: number;
  positionMs: number;
  shuffled: boolean;
  repeatMode: string;
  source: QueueSource | null;
  naturalOrder: TrackId[];
  currentTrack?: SavedQueueTrack;
}

export interface QueueToSave {
  trackIds: TrackId[];
  naturalOrder: TrackId[];
  currentIndex: number;
  positionMs: number;
  shuffled: boolean;
  repeatMode: RepeatMode;
  source: QueueSource | null;
}

export function asRepeatMode(value: unknown): RepeatMode | null {
  return value === 'off' || value === 'all' || value === 'one' ? value : null;
}
