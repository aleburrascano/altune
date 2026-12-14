import type { PlayTrigger } from '@features/playback/core/playStart';
import type { RepeatMode } from '@features/playback/core/queue';
import type { QueueTrack } from '@features/playback/core/track';
import type { SavedSource } from '@features/playback/ports/playbackPorts';
import type { FailureKind } from '@shared/failure';

export type PlayerPhase = 'idle' | 'loading' | 'playing' | 'paused' | 'ended' | 'failed';

export type PlayFailure = FailureKind | 'unplayable';

export interface PlayerSnapshot {
  readonly current: QueueTrack | null;
  readonly phase: PlayerPhase;
  readonly positionMs: number;
  readonly durationMs: number;
  readonly queue: readonly QueueTrack[];
  readonly currentIndex: number;
  readonly repeat: RepeatMode;
  readonly shuffled: boolean;
  readonly failure: PlayFailure | null;
  readonly rate: number;
  readonly volume: number;
  readonly sleepMinutesLeft: number | null;
  readonly playingFrom: SavedSource | null;
  readonly currentUnavailable: boolean;
}

export interface Player {
  getSnapshot: () => PlayerSnapshot;
  subscribe: (listener: () => void) => () => void;
  playTracks: (tracks: readonly QueueTrack[], startIndex: number) => void;
  playNext: (tracks: readonly QueueTrack[]) => void;
  enqueue: (tracks: readonly QueueTrack[]) => void;
  toggle: () => void;
  pause: () => void;
  resume: (trigger?: PlayTrigger) => void;
  seek: (positionMs: number) => void;
  skipNext: (trigger?: PlayTrigger) => void;
  skipPrevious: (trigger?: PlayTrigger) => void;
  jumpTo: (index: number) => void;
  moveEntry: (from: number, to: number) => void;
  removeEntry: (index: number) => void;
  toggleShuffle: () => void;
  cycleRepeat: () => void;
  retry: () => void;
  setRate: (rate: number) => void;
  setVolume: (volume: number) => void;
  startSleep: (minutes: number) => void;
  cancelSleep: () => void;
  warm: (trackIds: readonly string[]) => void;
  start: () => void;
  flush: () => void;
  reset: () => void;
}
