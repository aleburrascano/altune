import type { RefreshTrigger, RefreshWatch, RestoreSteps, SessionObserver } from '@shared/auth';
import type { Journey, Telemetry } from '@shared/telemetry';
import {
  beginAppOpened,
  beginRefreshFailed,
  beginRefreshStarted,
  endRefreshDone,
  endSessionResolved,
  endSessionState,
} from '@shared/telemetry';
import { monotonicNow } from '@shared/timing';

const HOUR_MS = 3_600_000;

const IDLE_WATCH: RefreshWatch = {
  succeeded: () => undefined,
  failed: () => undefined,
};

function roundedMs(ms: number | undefined): number | undefined {
  return ms === undefined ? undefined : Math.max(0, Math.round(ms));
}

export interface SessionTelemetry {
  readonly observer: SessionObserver;
  bind(telemetry: Telemetry): void;
  forkOpened(): Journey<'app_opened'> | null;
}

export function createSessionTelemetry(nowMs: () => number = monotonicNow): SessionTelemetry {
  let bound: Telemetry | null = null;
  let opened: Journey<'app_opened'> | null = null;
  const waiting: ((telemetry: Telemetry) => void)[] = [];
  const refreshedAt: number[] = [];

  function whenBound(act: (telemetry: Telemetry) => void): void {
    if (bound === null) waiting.push(act);
    else act(bound);
  }

  function refreshesInLastHour(now: number): number {
    refreshedAt.push(now);
    while (refreshedAt.length > 0 && now - (refreshedAt[0] ?? now) > HOUR_MS) refreshedAt.shift();
    return refreshedAt.length;
  }

  function watchRefresh(telemetry: Telemetry, trigger: RefreshTrigger): RefreshWatch {
    const started = beginRefreshStarted(telemetry.journeyEnv);
    telemetry.record(started.event);
    return {
      succeeded(steps) {
        const done = endRefreshDone(started.journey, {
          refresh_request_ms: Math.round(steps.requestMs),
          persist_session_ms: Math.round(steps.persistMs),
          refreshes_per_hour: refreshesInLastHour(nowMs()),
          trigger,
        });
        if (done !== undefined) telemetry.record(done);
      },
      failed(transient, sessionKept) {
        const failed = beginRefreshFailed(telemetry.journeyEnv, { transient_failure: transient });
        telemetry.record(failed.event);
        const state = endSessionState(failed.journey, { session_kept: sessionKept });
        if (state !== undefined) telemetry.record(state);
      },
    };
  }

  function resolved(telemetry: Telemetry, signedIn: boolean, steps: RestoreSteps): void {
    if (opened === null) return;
    const event = endSessionResolved(opened, {
      signed_in: signedIn,
      read_stored_session_ms: Math.round(steps.readStoredMs),
      refresh_request_ms: roundedMs(steps.refreshRequestMs),
      persist_session_ms: roundedMs(steps.persistMs),
    });
    if (event !== undefined) telemetry.record(event);
  }

  return {
    observer: {
      nowMs,
      restored: (signedIn, steps) => {
        whenBound((telemetry) => {
          resolved(telemetry, signedIn, steps);
        });
      },
      refreshing: (trigger) => (bound === null ? IDLE_WATCH : watchRefresh(bound, trigger)),
    },
    forkOpened: () => opened?.fork() ?? null,
    bind(telemetry) {
      bound = telemetry;
      const started = beginAppOpened(telemetry.journeyEnv);
      opened = started.journey;
      telemetry.record(started.event);
      for (const act of waiting.splice(0)) act(telemetry);
    },
  };
}
