import { State } from 'react-native-track-player';

import type { Telemetry } from '@shared/telemetry';
import { wallNow } from '@shared/timing';

import { warnPlayback } from '@features/playback/core/errors';
import type { PlaybackHealth } from '@features/playback/core/playbackHealth';
import {
  createPlayStartTracker,
  type PlayStartProbes,
  type PlayTrigger,
} from '@features/playback/core/playStartTrace';

export type { PlayTrigger };

const LOADS_NEW_AUDIO: ReadonlySet<PlayTrigger> = new Set(['play', 'queue']);
const PROGRESS_POLL_MS = 250;

export interface PlayStartDeps extends PlayStartProbes {
  readPositionMs(): Promise<number>;
}

export interface PlayStartTiming {
  markPlayRequested(trigger: PlayTrigger): void;
  noteUrlsResolved(): void;
  noteLocal(local: boolean): void;
  noteSetupNeeded(): void;
  notePlaybackState(state: State | undefined): void;
  reset(): void;
}

export function createPlayStartTiming(
  health: PlaybackHealth,
  telemetry: Pick<Telemetry, 'recordEvent'>,
  deps: PlayStartDeps,
): PlayStartTiming {
  const tracker = createPlayStartTracker(health, telemetry, wallNow, deps);
  let isAudible = false;
  let pollTimer: ReturnType<typeof setTimeout> | undefined;
  let isPolling = false;

  function changesWhatIsHeard(trigger: PlayTrigger): boolean {
    return !isAudible || LOADS_NEW_AUDIO.has(trigger);
  }

  function pollProgress(): void {
    pollTimer = undefined;
    if (isPolling || !tracker.isAwaitingProgress()) return;
    isPolling = true;
    deps
      .readPositionMs()
      .then((positionMs) => tracker.noteProgress(positionMs))
      .catch((err: unknown) => warnPlayback('failed to read the position of a new start', {}, err))
      .finally(() => {
        isPolling = false;
        schedulePoll();
      });
  }

  function schedulePoll(): void {
    if (pollTimer !== undefined || !tracker.isAwaitingProgress()) return;
    pollTimer = setTimeout(pollProgress, PROGRESS_POLL_MS);
  }

  function markPlayRequested(trigger: PlayTrigger): void {
    const isRetryWhileSilent = tracker.isPending();
    if (isRetryWhileSilent || !changesWhatIsHeard(trigger)) return;
    tracker.begin(trigger);
  }

  function notePlaybackState(state: State | undefined): void {
    isAudible = state === State.Playing;
    if (state === State.Ready) tracker.noteReady();
    if (!isAudible) {
      tracker.noteNotPlaying();
      return;
    }
    tracker.notePlaying();
    if (tracker.isAwaitingProgress()) pollProgress();
  }

  function reset(): void {
    clearTimeout(pollTimer);
    pollTimer = undefined;
    tracker.reset();
    isAudible = false;
  }

  return {
    markPlayRequested,
    noteUrlsResolved: () => tracker.noteUrlsResolved(),
    noteLocal: (local) => tracker.noteLocal(local),
    noteSetupNeeded: () => tracker.noteSetupNeeded(),
    notePlaybackState,
    reset,
  };
}
