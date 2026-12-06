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
const PROGRESS_WINDOW_MS = 5000;

const AUDIO_ROUTE_UNKNOWN = 'unknown';

export interface PlayStartProbes {
  readonly launchedAt: number;
  isSessionRenewing(): boolean;
}

interface Marks {
  readonly requestedAt: number;
  readonly firstSinceLaunch: boolean;
  readonly sinceLaunchMs: number;
  readonly sessionRenewing: boolean;
  urlsAt: number | null;
  readyAt: number | null;
  local: boolean;
  prefetched: boolean;
  setupNeeded: boolean;
  acquiredMs: number | null;
}

interface Pending {
  readonly trigger: PlayTrigger;
  readonly cold: boolean;
  readonly marks: Marks;
  readonly giveUp: ReturnType<typeof setTimeout>;
}

interface AwaitingProgress {
  readonly start: Pending;
  readonly payload: JsonObject;
  readonly playingAt: number;
  readonly deadline: ReturnType<typeof setTimeout>;
  baselineMs: number | null;
}

export interface PlayStartTracker {
  isPending(): boolean;
  isAwaitingProgress(): boolean;
  begin(trigger: PlayTrigger): void;
  noteUrlsResolved(): void;
  noteReady(): void;
  noteLocal(local: boolean): void;
  notePrefetched(prefetched: boolean): void;
  noteSetupNeeded(): void;
  noteAcquired(waitedMs: number): void;
  notePlaying(): void;
  noteProgress(positionMs: number): void;
  noteNotPlaying(): void;
  cancel(): void;
  reset(): void;
}

function sinceMs(from: number, to: number): number {
  return Math.max(0, Math.round(to - from));
}

function stepPayload(marks: Marks, now: number): JsonObject {
  const { requestedAt, urlsAt, readyAt, acquiredMs } = marks;
  const steps: readonly (readonly [string, number | boolean | string | null])[] = [
    ['start_ms', sinceMs(requestedAt, now)],
    ['urls_ms', urlsAt === null ? null : sinceMs(requestedAt, urlsAt)],
    ['ready_ms', readyAt === null ? null : sinceMs(requestedAt, readyAt)],
    ['prefetched', marks.prefetched],
    ['local', marks.local],
    ['acquired', acquiredMs !== null],
    ['acquire_ms', acquiredMs === null ? null : sinceMs(0, acquiredMs)],
    ['first_play_since_launch', marks.firstSinceLaunch],
    ['since_launch_ms', marks.sinceLaunchMs],
    ['session_restoring', marks.sessionRenewing],
    ['setup_needed', marks.setupNeeded],
    ['route', AUDIO_ROUTE_UNKNOWN],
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
  probes: PlayStartProbes,
): PlayStartTracker {
  let pending: Pending | null = null;
  let awaiting: AwaitingProgress | null = null;
  let hasBeenAudible = false;
  let hasBegun = false;

  function send(start: Pending, outcome: PlayStartOutcome, stepPart: JsonObject): void {
    const { trigger, cold } = start;
    const payload = { outcome, trigger, cold, ...stepPart };
    telemetry.recordEvent({ type: 'play_start', payload }).catch(warnRecordFailed);
  }

  function take(): Pending | null {
    const start = pending;
    if (start === null) return null;
    pending = null;
    clearTimeout(start.giveUp);
    return start;
  }

  function finishProgress(progressMs: number | undefined): void {
    const waiting = awaiting;
    if (waiting === null) return;
    awaiting = null;
    clearTimeout(waiting.deadline);
    const payload =
      progressMs === undefined ? waiting.payload : { ...waiting.payload, progress_ms: progressMs };
    send(waiting.start, 'playing', payload);
  }

  function settle(outcome: PlayStartOutcome): void {
    const start = take();
    if (start === null) return;
    const at = now();
    const stepPart = stepPayload(start.marks, at);
    if (outcome === 'never_started') {
      send(start, outcome, stepPart);
      return;
    }
    hasBeenAudible = true;
    recordPlayStarted(health, at - start.marks.requestedAt);
    awaiting = {
      start,
      payload: stepPart,
      playingAt: at,
      deadline: setTimeout(() => finishProgress(undefined), PROGRESS_WINDOW_MS),
      baselineMs: null,
    };
  }

  function mark(change: (marks: Marks) => void): void {
    if (pending !== null) change(pending.marks);
  }

  function begin(trigger: PlayTrigger): void {
    finishProgress(undefined);
    take();
    const requestedAt = now();
    const firstSinceLaunch = !hasBegun;
    hasBegun = true;
    pending = {
      trigger,
      cold: !hasBeenAudible,
      marks: {
        requestedAt,
        firstSinceLaunch,
        sinceLaunchMs: sinceMs(probes.launchedAt, requestedAt),
        sessionRenewing: probes.isSessionRenewing(),
        urlsAt: null,
        readyAt: null,
        local: false,
        prefetched: false,
        setupNeeded: false,
        acquiredMs: null,
      },
      giveUp: setTimeout(() => settle('never_started'), GIVE_UP_MS),
    };
    recordPlayAttempt(health);
  }

  function noteProgress(positionMs: number): void {
    const waiting = awaiting;
    if (waiting === null) return;
    waiting.baselineMs ??= positionMs;
    if (positionMs > waiting.baselineMs) finishProgress(sinceMs(waiting.playingAt, now()));
  }

  return {
    isPending: () => pending !== null,
    isAwaitingProgress: () => awaiting !== null,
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
    noteSetupNeeded: () =>
      mark((m) => {
        m.setupNeeded = true;
      }),
    noteAcquired: (waitedMs) =>
      mark((m) => {
        m.acquiredMs = waitedMs;
      }),
    notePlaying: () => settle('playing'),
    noteProgress,
    noteNotPlaying: () => finishProgress(undefined),
    cancel: () => {
      finishProgress(undefined);
      take();
    },
    reset: () => {
      take();
      if (awaiting !== null) clearTimeout(awaiting.deadline);
      awaiting = null;
      hasBeenAudible = false;
    },
  };
}
