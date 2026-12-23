import type {
  LifecycleEvent,
  LifecycleState,
  Row,
  TimerCommand,
} from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, nextLifecycle, rowOf, waitMs } from '@features/download/core/lifecycle';
import { isRunning } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { shownDownloads } from '@features/download/core/shownDownloads';
import type { DownloadsState, Scheduler } from '@features/download/ports/downloadPorts';

export interface DownloadsStore {
  getState(): LifecycleState;
  getShown(): DownloadsState;
  subscribe(listener: () => void): () => void;
  send(event: LifecycleEvent): boolean;
  interrupted(): void;
  reconnected(): void;
  reset(): void;
}

function shownOf(items: readonly ShownDownload[], isInterrupted: boolean): DownloadsState {
  return { items, interrupted: isInterrupted && items.some((item) => isRunning(item.phase)) };
}

export function createDownloadsStore(scheduler: Scheduler): DownloadsStore {
  let state = EMPTY_LIFECYCLE;
  let isInterrupted = false;
  let shown = shownOf([], isInterrupted);
  const listeners = new Set<() => void>();
  const timers = new Map<string, () => void>();

  function publish(items: readonly ShownDownload[]): void {
    shown = shownOf(items, isInterrupted);
    listeners.forEach((listener) => {
      listener();
    });
  }

  function stop(trackId: string): void {
    timers.get(trackId)?.();
    timers.delete(trackId);
  }

  function start(trackId: string, row: Row | undefined): void {
    stop(trackId);
    if (row?.phase !== 'completed' && row?.phase !== 'done' && row?.phase !== 'failed') return;
    const cancel = scheduler.after(waitMs(row.phase), () => {
      send({ type: 'waitOver', trackId });
    });
    timers.set(trackId, cancel);
  }

  function run(command: TimerCommand): void {
    switch (command.kind) {
      case 'start':
        start(command.trackId, rowOf(state, command.trackId));
        return;
      case 'stop':
        stop(command.trackId);
        return;
      case 'stopAll':
        [...timers.keys()].forEach(stop);
        return;
    }
  }

  function send(event: LifecycleEvent): boolean {
    const step = nextLifecycle(state, event);
    if (step === null) return false;
    state = step.state;
    step.commands.forEach(run);
    publish(shownDownloads(state));
    return true;
  }

  function setInterrupted(next: boolean): void {
    if (next === isInterrupted) return;
    isInterrupted = next;
    publish(shown.items);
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
    interrupted: () => {
      setInterrupted(true);
    },
    reconnected: () => {
      setInterrupted(false);
    },
    reset: () => {
      isInterrupted = false;
      send({ type: 'signedOut' });
    },
  };
}
