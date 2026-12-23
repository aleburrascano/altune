import type { LifecycleEvent, TimerCommand } from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, nextLifecycle } from '@features/download/core/lifecycle';
import { isFailed, isRunning } from '@features/download/core/phase';
import type { RetryRefusal } from '@features/download/core/retry';
import type { FollowedDownloads } from '@features/download/core/shownDownloads';
import { shownDownloads } from '@features/download/core/shownDownloads';
import type { DownloadsState, Scheduler } from '@features/download/ports/downloadPorts';

interface FollowedState extends FollowedDownloads {
  readonly interrupted: boolean;
}

export interface DownloadsStore {
  getState(): FollowedState;
  getShown(): DownloadsState;
  subscribe(listener: () => void): () => void;
  send(event: LifecycleEvent): boolean;
  noteReason(trackId: string, reason: string): void;
  noteRefusal(trackId: string, refusal: RetryRefusal): void;
  interrupted(): void;
  reconnected(): void;
  reset(): void;
}

const INITIAL: FollowedState = {
  lifecycle: EMPTY_LIFECYCLE,
  reasons: {},
  refusals: {},
  interrupted: false,
};

function stillFailed(
  reasons: FollowedState['reasons'],
  lifecycle: FollowedState['lifecycle'],
): FollowedState['reasons'] {
  const kept = Object.entries(reasons).filter(([trackId]) =>
    isFailed(lifecycle.entries[trackId]?.phase),
  );
  return kept.length === Object.keys(reasons).length ? reasons : Object.fromEntries(kept);
}

function stillRefused(
  refusals: FollowedState['refusals'],
  lifecycle: FollowedState['lifecycle'],
): FollowedState['refusals'] {
  const kept = Object.entries(refusals).filter(
    ([trackId]) => lifecycle.entries[trackId]?.phase === 'failed',
  );
  return kept.length === Object.keys(refusals).length ? refusals : Object.fromEntries(kept);
}

function shownOf(state: FollowedState): DownloadsState {
  const items = shownDownloads(state);
  return { items, interrupted: state.interrupted && items.some((item) => isRunning(item.phase)) };
}

export function createDownloadsStore(scheduler: Scheduler): DownloadsStore {
  let state = INITIAL;
  let shown = shownOf(INITIAL);
  const listeners = new Set<() => void>();
  const timers = new Map<string, () => void>();

  function publish(next: FollowedState): void {
    state = next;
    shown = shownOf(next);
    listeners.forEach((listener) => {
      listener();
    });
  }

  function cancel(trackId: string): void {
    timers.get(trackId)?.();
    timers.delete(trackId);
  }

  function run(command: TimerCommand): void {
    switch (command.kind) {
      case 'clear':
        cancel(command.trackId);
        return;
      case 'clearAll':
        timers.forEach((stop) => {
          stop();
        });
        timers.clear();
        return;
      case 'start': {
        cancel(command.trackId);
        const { trackId, timer } = command;
        timers.set(
          trackId,
          scheduler.after(command.ms, () => {
            timers.delete(trackId);
            send({ type: 'timer', trackId, timer });
          }),
        );
        return;
      }
    }
  }

  function send(event: LifecycleEvent): boolean {
    const step = nextLifecycle(state.lifecycle, event);
    if (step === null) return false;
    step.commands.forEach(run);
    publish({
      ...state,
      lifecycle: step.state,
      reasons: stillFailed(state.reasons, step.state),
      refusals: stillRefused(state.refusals, step.state),
    });
    return true;
  }

  function noteReason(trackId: string, reason: string): void {
    if (!isFailed(state.lifecycle.entries[trackId]?.phase)) return;
    if (state.reasons[trackId] === reason) return;
    publish({ ...state, reasons: { ...state.reasons, [trackId]: reason } });
  }

  function noteRefusal(trackId: string, refusal: RetryRefusal): void {
    if (state.lifecycle.entries[trackId]?.phase !== 'failed') return;
    publish({ ...state, refusals: { ...state.refusals, [trackId]: refusal } });
  }

  return {
    getState: () => state,
    getShown: () => shown,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    send,
    noteReason,
    noteRefusal,
    interrupted: () => {
      publish({ ...state, interrupted: true });
    },
    reconnected: () => {
      if (state.interrupted) publish({ ...state, interrupted: false });
    },
    reset: () => {
      send({ type: 'signedOut' });
      publish(INITIAL);
    },
  };
}
