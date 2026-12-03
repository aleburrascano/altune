import type { PlaybackTrack } from '@shared/catalog';

import type { QueueSource, RepeatMode } from '@features/player/core/queueTypes';

export interface SavedQueueTrack {
  id: string;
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
  trackIds: string[];
  currentIndex: number;
  positionMs: number;
  shuffled: boolean;
  repeatMode: string;
  source: QueueSource | null;
  naturalOrder: string[];
  currentTrack?: SavedQueueTrack;
}

export interface QueueToSave {
  trackIds: string[];
  naturalOrder: string[];
  currentIndex: number;
  positionMs: number;
  shuffled: boolean;
  repeatMode: RepeatMode;
  source: QueueSource | null;
}

export function asRepeatMode(value: unknown): RepeatMode | null {
  return value === 'off' || value === 'all' || value === 'one' ? value : null;
}
