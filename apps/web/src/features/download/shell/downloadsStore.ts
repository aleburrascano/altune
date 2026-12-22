import type { LifecycleEvent, TimerCommand } from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, nextLifecycle } from '@features/download/core/lifecycle';
import { isFailed } from '@features/download/core/phase';
import type { StreamState } from '@features/download/core/stream';
import type { DownloadsState, Scheduler } from '@features/download/ports/downloadPorts';

export interface DownloadsStore {
  getState(): DownloadsState;
  subscribe(listener: () => void): () => void;
  send(event: LifecycleEvent): boolean;
  noteReason(trackId: string, reason: string): void;
  setStream(stream: StreamState): void;
  reset(): void;
}

const INITIAL: DownloadsState = { lifecycle: EMPTY_LIFECYCLE, reasons: {}, stream: 'connecting' };

function stillFailed(
  reasons: DownloadsState['reasons'],
  lifecycle: DownloadsState['lifecycle'],
): DownloadsState['reasons'] {
  const kept = Object.entries(reasons).filter(([trackId]) =>
    isFailed(lifecycle.entries[trackId]?.phase),
  );
  return kept.length === Object.keys(reasons).length ? reasons : Object.fromEntries(kept);
}

export function createDownloadsStore(scheduler: Scheduler): DownloadsStore {
  let state = INITIAL;
  const listeners = new Set<() => void>();
  const timers = new Map<string, () => void>();

  function publish(next: DownloadsState): void {
    state = next;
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
    });
    return true;
  }

  function noteReason(trackId: string, reason: string): void {
    if (!isFailed(state.lifecycle.entries[trackId]?.phase)) return;
    if (state.reasons[trackId] === reason) return;
    publish({ ...state, reasons: { ...state.reasons, [trackId]: reason } });
  }

  return {
    getState: () => state,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    send,
    noteReason,
    setStream: (stream) => {
      if (stream !== state.stream) publish({ ...state, stream });
    },
    reset: () => {
      send({ type: 'signedOut' });
      publish(INITIAL);
    },
  };
}
