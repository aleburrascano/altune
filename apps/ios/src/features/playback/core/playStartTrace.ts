import type { JsonObject } from '@shared/files';
import type { Telemetry } from '@shared/telemetry';

import {
  recordPlayAttempt,
  recordPlayStarted,
  type PlaybackHealth,
} from '@features/playback/core/playbackHealth';
import { warnPlayback } from '@features/playback/core/errors';

export type PlayTrigger = 'play' | 'queue' | 'resume' | 'remote';

export type PlayStartOutcome = 'playing' | 'never_started';

const GIVE_UP_MS = 60_000;

interface Marks {
  readonly requestedAt: number;
  urlsAt: number | null;
  readyAt: number | null;
  local: boolean;
  prefetched: boolean;
  acquiredMs: number | null;
}

interface Pending {
  readonly trigger: PlayTrigger;
  readonly cold: boolean;
  readonly marks: Marks;
  readonly giveUp: ReturnType<typeof setTimeout>;
}

export interface PlayStartTracker {
  isPending(): boolean;
  begin(trigger: PlayTrigger): void;
  noteUrlsResolved(): void;
  noteReady(): void;
  noteLocal(local: boolean): void;
  notePrefetched(prefetched: boolean): void;
  noteAcquired(waitedMs: number): void;
  notePlaying(): void;
  cancel(): void;
  reset(): void;
}

function sinceMs(from: number, to: number): number {
  return Math.max(0, Math.round(to - from));
}

function stepPayload(marks: Marks, now: number): JsonObject {
  const { requestedAt, urlsAt, readyAt, acquiredMs } = marks;
  const steps: readonly (readonly [string, number | boolean | null])[] = [
    ['start_ms', sinceMs(requestedAt, now)],
    ['urls_ms', urlsAt === null ? null : sinceMs(requestedAt, urlsAt)],
    ['ready_ms', readyAt === null ? null : sinceMs(requestedAt, readyAt)],
    ['prefetched', marks.prefetched],
    ['local', marks.local],
    ['acquired', acquiredMs !== null],
    ['acquire_ms', acquiredMs === null ? null : sinceMs(0, acquiredMs)],
  ];
  return Object.fromEntries(steps.filter(([, value]) => value !== null));
}

function warnRecordFailed(err: unknown): void {
  warnPlayback('failed to record play start', {}, err);
}

export function createPlayStartTracker(
  health: PlaybackHealth,
  telemetry: Pick<Telemetry, 'recordEvent'>,
  now: () => number,
): PlayStartTracker {
  let pending: Pending | null = null;
  let hasBeenAudible = false;

  function send(start: Pending, outcome: PlayStartOutcome): void {
    const { trigger, cold, marks } = start;
    const payload = { outcome, trigger, cold, ...stepPayload(marks, now()) };
    telemetry.recordEvent({ type: 'play_start', payload }).catch(warnRecordFailed);
  }

  function take(): Pending | null {
    const start = pending;
    if (start === null) return null;
    pending = null;
    clearTimeout(start.giveUp);
    return start;
  }

  function settle(outcome: PlayStartOutcome): void {
    const start = take();
    if (start === null) return;
    if (outcome === 'playing') {
      hasBeenAudible = true;
      recordPlayStarted(health, now() - start.marks.requestedAt);
    }
    send(start, outcome);
  }

  function mark(change: (marks: Marks) => void): void {
    if (pending !== null) change(pending.marks);
  }

  function begin(trigger: PlayTrigger): void {
    take();
    pending = {
      trigger,
      cold: !hasBeenAudible,
      marks: {
        requestedAt: now(),
        urlsAt: null,
        readyAt: null,
        local: false,
        prefetched: false,
        acquiredMs: null,
      },
      giveUp: setTimeout(() => settle('never_started'), GIVE_UP_MS),
    };
    recordPlayAttempt(health);
  }

  return {
    isPending: () => pending !== null,
    begin,
    noteUrlsResolved: () =>
      mark((m) => {
        m.urlsAt ??= now();
      }),
    noteReady: () =>
      mark((m) => {
        m.readyAt ??= now();
      }),
    noteLocal: (local) =>
      mark((m) => {
        m.local = local;
      }),
    notePrefetched: (prefetched) =>
      mark((m) => {
        m.prefetched = prefetched;
      }),
    noteAcquired: (waitedMs) =>
      mark((m) => {
        m.acquiredMs = waitedMs;
      }),
    notePlaying: () => settle('playing'),
    cancel: () => void take(),
    reset: () => {
      take();
      hasBeenAudible = false;
    },
  };
}
