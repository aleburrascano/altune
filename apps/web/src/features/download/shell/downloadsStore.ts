import type {
  LifecycleEvent,
  LifecycleState,
  Row,
  TimerCommand,
} from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, nextLifecycle, rowOf, waitMs } from '@features/download/core/lifecycle';
import type { DownloadsState, ShownDownload } from '@features/download/core/shownDownloads';
import { shownDownloads, shownState } from '@features/download/core/shownDownloads';
import type { Scheduler } from '@features/download/ports/downloadPorts';

export interface DownloadsStore {
  readonly getState: () => LifecycleState;
  readonly getShown: () => DownloadsState;
  readonly subscribe: (listener: () => void) => () => void;
  readonly send: (event: LifecycleEvent) => boolean;
  readonly setCutOff: (isCutOff: boolean) => void;
  readonly reset: () => void;
}

export function createDownloadsStore(scheduler: Scheduler): DownloadsStore {
  let state = EMPTY_LIFECYCLE;
  let isCutOff = false;
  let shown = shownState([], isCutOff);
  const listeners = new Set<() => void>();
  const timers = new Map<string, () => void>();

  function publish(items: readonly ShownDownload[]): void {
    shown = shownState(items, isCutOff);
    listeners.forEach((listener) => {
      listener();
    });
  }

  function stop(trackId: string): void {
    const cancel = timers.get(trackId);
    if (timers.delete(trackId)) cancel?.();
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

  function setCutOff(next: boolean): void {
    if (next === isCutOff) return;
    isCutOff = next;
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
    setCutOff,
    reset: () => {
      send({ type: 'signedOut' });
    },
  };
}
