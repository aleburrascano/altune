import type { PlayMarks, PlayTrigger } from '@features/playback/core/playStart';
import { sinceMs, stepPayload } from '@features/playback/core/playStart';
import type {
  PlayerProbes,
  PlayStartPayload,
  TelemetryPort,
} from '@features/playback/ports/playbackPorts';
import { warn } from '@shared/log';
import { idOf } from '@shared/telemetry';

const AUDIO_ROUTE_UNKNOWN = 'unknown';
const GIVE_UP_MS = 60_000;
const PROGRESS_WINDOW_MS = 5000;

type Outcome = 'playing' | 'never_started';

interface Pending {
  readonly trigger: PlayTrigger;
  readonly cold: boolean;
  readonly marks: PlayMarks;
  readonly giveUp: ReturnType<typeof setTimeout>;
}

interface AwaitingProgress {
  readonly start: Pending;
  readonly payload: PlayStartPayload;
  readonly playingAt: number;
  readonly deadline: ReturnType<typeof setTimeout>;
  baselineMs: number | null;
}

export interface PlayStartTracker {
  begin(trigger: PlayTrigger): void;
  noteUrlsResolved(): void;
  noteReady(): void;
  noteCacheHit(): void;
  noteUrlPrefetched(): void;
  notePlaying(): void;
  noteProgress(positionMs: number): void;
  noteNotPlaying(): void;
  wasUrlPrefetched(): boolean;
  cancel(): void;
  reset(): void;
}

export interface PlayStartDeps {
  readonly telemetry: TelemetryPort;
  readonly now: () => number;
  readonly probes: PlayerProbes;
}

export function createPlayStartTracker({
  telemetry,
  now,
  probes,
}: PlayStartDeps): PlayStartTracker {
  let pending: Pending | null = null;
  let awaiting: AwaitingProgress | null = null;
  let hasBeenAudible = false;
  let hasBegun = false;

  function send(start: Pending, outcome: Outcome, steps: PlayStartPayload): void {
    const payload: PlayStartPayload = {
      ...steps,
      outcome,
      route: idOf('route', AUDIO_ROUTE_UNKNOWN),
      trigger: start.trigger,
      cold: start.cold,
    };
    telemetry.recordPlayStart(payload).catch((error: unknown) => {
      warn('[playback] failed to record a play start', error);
    });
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

  function settle(outcome: Outcome): void {
    const start = take();
    if (start === null) return;
    const at = now();
    const steps = stepPayload(start.marks, at);
    if (outcome === 'never_started') {
      send(start, outcome, steps);
      return;
    }
    hasBeenAudible = true;
    awaiting = {
      start,
      payload: steps,
      playingAt: at,
      deadline: setTimeout(() => {
        finishProgress(undefined);
      }, PROGRESS_WINDOW_MS),
      baselineMs: null,
    };
  }

  function mark(change: (marks: PlayMarks) => void): void {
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
        cacheHit: false,
        urlPrefetched: false,
      },
      giveUp: setTimeout(() => {
        settle('never_started');
      }, GIVE_UP_MS),
    };
  }

  function noteProgress(positionMs: number): void {
    const waiting = awaiting;
    if (waiting === null) return;
    waiting.baselineMs ??= positionMs;
    if (positionMs > waiting.baselineMs) finishProgress(sinceMs(waiting.playingAt, now()));
  }

  return {
    begin,
    noteUrlsResolved: () => {
      mark((marks) => {
        marks.urlsAt ??= now();
      });
    },
    noteReady: () => {
      mark((marks) => {
        marks.readyAt ??= now();
      });
    },
    noteCacheHit: () => {
      mark((marks) => {
        marks.cacheHit = true;
      });
    },
    noteUrlPrefetched: () => {
      mark((marks) => {
        marks.urlPrefetched = true;
      });
    },
    notePlaying: () => {
      settle('playing');
    },
    noteProgress,
    wasUrlPrefetched: () => pending?.marks.urlPrefetched ?? false,
    noteNotPlaying: () => {
      finishProgress(undefined);
    },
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
