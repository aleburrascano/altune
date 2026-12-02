import { type RepeatMode } from '@shared/playback';
import type { QueueSource } from '@shared/catalog';

export interface SavedQueueTrack {
  id: string;
  title: string;
  artist: string;
  artworkUrl: string | null;
  durationSeconds: number | null;
  acquisitionStatus: string;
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
