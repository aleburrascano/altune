import { State } from 'react-native-track-player';

import type { JsonObject } from '@shared/files';
import type { Telemetry } from '@shared/telemetry';
import { wallNow } from '@shared/timing';

import {
  recordPlayAttempt,
  recordPlayStarted,
  type PlaybackHealth,
} from '@features/playback/core/playbackHealth';
import { warnPlayback } from '@features/playback/core/errors';

export type PlayTrigger = 'play' | 'queue' | 'resume' | 'remote';

const GIVE_UP_MS = 60_000;

interface PendingStart {
  trigger: PlayTrigger;
  requestedAt: number;
  cold: boolean;
  giveUp: ReturnType<typeof setTimeout>;
}

type PlayStartOutcome = 'playing' | 'never_started';

const LOADS_NEW_AUDIO: ReadonlySet<PlayTrigger> = new Set(['play', 'queue']);

export interface PlayStartTiming {
  markPlayRequested(trigger: PlayTrigger): void;
  notePlaybackState(state: State | undefined): void;
  reset(): void;
}

function playStartPayload(start: PendingStart, outcome: PlayStartOutcome): JsonObject {
  const { trigger, cold } = start;
  return { outcome, trigger, cold, start_ms: wallNow() - start.requestedAt };
}

function warnRecordFailed(err: unknown): void {
  warnPlayback('failed to record play start', {}, err);
}

function sendPlayStart(
  { recordEvent }: Pick<Telemetry, 'recordEvent'>,
  start: PendingStart,
  outcome: PlayStartOutcome,
): void {
  const payload = playStartPayload(start, outcome);
  recordEvent({ type: 'play_start', payload }).catch(warnRecordFailed);
}

export function createPlayStartTiming(
  health: PlaybackHealth,
  telemetry: Pick<Telemetry, 'recordEvent'>,
): PlayStartTiming {
  let pending: PendingStart | null = null;
  let isAudible = false;
  let hasBeenAudible = false;

  function changesWhatIsHeard(trigger: PlayTrigger): boolean {
    return !isAudible || LOADS_NEW_AUDIO.has(trigger);
  }

  function settle(outcome: PlayStartOutcome): void {
    const start = pending;
    if (start === null) return;
    pending = null;
    clearTimeout(start.giveUp);
    if (outcome === 'playing') {
      hasBeenAudible = true;
      recordPlayStarted(health, wallNow() - start.requestedAt);
    }
    sendPlayStart(telemetry, start, outcome);
  }

  function markPlayRequested(trigger: PlayTrigger): void {
    const isRetryWhileSilent = pending !== null;
    if (isRetryWhileSilent || !changesWhatIsHeard(trigger)) return;
    pending = {
      trigger,
      requestedAt: wallNow(),
      cold: !hasBeenAudible,
      giveUp: setTimeout(() => settle('never_started'), GIVE_UP_MS),
    };
    recordPlayAttempt(health);
  }

  function notePlaybackState(state: State | undefined): void {
    isAudible = state === State.Playing;
    if (isAudible) settle('playing');
  }

  function reset(): void {
    if (pending !== null) clearTimeout(pending.giveUp);
    pending = null;
    isAudible = false;
    hasBeenAudible = false;
  }

  return { markPlayRequested, notePlaybackState, reset };
}
