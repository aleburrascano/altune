import { createStore, type StoreApi } from 'zustand/vanilla';

import {
  type PlaybackErrorKind,
  type TrackKey,
  trackKey,
  type PlaybackTrack,
} from '@shared/catalog';

import {
  classifyPlaybackFailure,
  redactPlaybackErrorMessage,
  warnPlayback,
} from '@features/playback/core/errors';
import { recordPlaybackFailure, type PlaybackHealth } from '@features/playback/core/playbackHealth';

interface PlaybackErrorState {
  key: TrackKey | null;
  kind: PlaybackErrorKind | null;
  message: string | null;
  report: (key: TrackKey, kind: PlaybackErrorKind, message: string) => void;
  clear: () => void;
}

export type PlaybackErrorStore = StoreApi<PlaybackErrorState>;

export interface PlaybackFailureSinks {
  error: PlaybackErrorStore;
  health: PlaybackHealth;
}

export function createPlaybackErrorStore(): PlaybackErrorStore {
  return createStore<PlaybackErrorState>((set) => ({
    key: null,
    kind: null,
    message: null,
    report: (key, kind, message) =>
      set({ key, kind, message: redactPlaybackErrorMessage(message) }),
    clear: () => set({ key: null, kind: null, message: null }),
  }));
}

export function reportPlaybackError(
  error: PlaybackErrorStore,
  key: TrackKey,
  kind: PlaybackErrorKind,
  message: string,
): void {
  error.getState().report(key, kind, message);
}

function loadFailureMessage(err: unknown): string {
  return err instanceof Error ? err.message : 'Failed to load audio';
}

export function reportLoadFailure(
  sinks: PlaybackFailureSinks,
  track: PlaybackTrack,
  err: unknown,
  message: string = loadFailureMessage(err),
): void {
  const kind = classifyPlaybackFailure(err);
  warnPlayback('track load failed', { kind }, err);
  recordPlaybackFailure(sinks.health, kind);
  reportPlaybackError(sinks.error, trackKey(track), kind, message);
}

export function clearPlaybackError(error: PlaybackErrorStore): void {
  error.getState().clear();
}
