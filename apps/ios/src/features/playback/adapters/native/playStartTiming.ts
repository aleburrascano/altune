import { State } from 'react-native-track-player';

import type { Telemetry } from '@shared/telemetry';
import { wallNow } from '@shared/timing';

import type { PlaybackHealth } from '@features/playback/core/playbackHealth';
import { createPlayStartTracker, type PlayTrigger } from '@features/playback/core/playStartTrace';

export type { PlayTrigger };

const LOADS_NEW_AUDIO: ReadonlySet<PlayTrigger> = new Set(['play', 'queue']);

export interface PlayStartTiming {
  markPlayRequested(trigger: PlayTrigger): void;
  noteUrlsResolved(): void;
  noteLocal(local: boolean): void;
  notePlaybackState(state: State | undefined): void;
  reset(): void;
}

export function createPlayStartTiming(
  health: PlaybackHealth,
  telemetry: Pick<Telemetry, 'recordEvent'>,
): PlayStartTiming {
  const tracker = createPlayStartTracker(health, telemetry, wallNow);
  let isAudible = false;

  function changesWhatIsHeard(trigger: PlayTrigger): boolean {
    return !isAudible || LOADS_NEW_AUDIO.has(trigger);
  }

  function markPlayRequested(trigger: PlayTrigger): void {
    const isRetryWhileSilent = tracker.isPending();
    if (isRetryWhileSilent || !changesWhatIsHeard(trigger)) return;
    tracker.begin(trigger);
  }

  function notePlaybackState(state: State | undefined): void {
    isAudible = state === State.Playing;
    if (isAudible) tracker.notePlaying();
    if (state === State.Ready) tracker.noteReady();
  }

  function reset(): void {
    tracker.reset();
    isAudible = false;
  }

  return {
    markPlayRequested,
    noteUrlsResolved: () => tracker.noteUrlsResolved(),
    noteLocal: (local) => tracker.noteLocal(local),
    notePlaybackState,
    reset,
  };
}
