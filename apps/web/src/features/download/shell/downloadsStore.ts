import type {
  LifecycleEvent,
  LifecycleState,
  Row,
  TimerCommand,
} from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, holdMs, nextLifecycle, rowOf } from '@features/download/core/lifecycle';
import type { DownloadsState, ShownDownload } from '@features/download/core/shownDownloads';
import { shownDownloads, shownState } from '@features/download/core/shownDownloads';
import type { DownloadLog, Scheduler } from '@features/download/ports/downloadPorts';
import { createCountdown } from '@features/download/shell/countdown';

export interface DownloadsStore {
  readonly getState: () => LifecycleState;
  readonly getShown: () => DownloadsState;
  readonly subscribe: (listener: () => void) => () => void;
  readonly send: (event: LifecycleEvent) => boolean;
  readonly setCutOff: (isCutOff: boolean) => void;
  readonly signOut: () => void;
}

export interface DownloadsStoreDeps {
  readonly scheduler: Scheduler;
  readonly now: () => number;
  readonly log: DownloadLog;
}

interface Account {
  hasLeft: boolean;
}

function kindOf(error: unknown): string {
  return error instanceof Error ? error.name : typeof error;
}

export function createDownloadsStore({ scheduler, now, log }: DownloadsStoreDeps): DownloadsStore {
  let state = EMPTY_LIFECYCLE;
  let isCutOff = false;
  let account: Account = { hasLeft: false };
  let shown = shownState([], isCutOff, now());
  const listeners = new Set<() => void>();
  const timers = new Map<string, () => void>();
  const countdown = createCountdown({
    scheduler,
    onSecond: () => {
      publish(shown.items);
    },
  });

  function publish(items: readonly ShownDownload[]): void {
    shown = shownState(items, isCutOff, now());
    countdown.follow(shown);
    const toldFor = account;
    listeners.forEach((listener) => {
      tell(listener, toldFor);
    });
  }

  function tell(listener: () => void, toldFor: Account): void {
    try {
      listener();
    } catch (error) {
      if (toldFor.hasLeft) return;
      log.warn(`[download] a screen broke when it was told of a change (${kindOf(error)})`);
    }
  }

  function stop(trackId: string): void {
    const cancel = timers.get(trackId);
    if (timers.delete(trackId)) cancel?.();
  }

  function start(trackId: string, row: Row | undefined): void {
    stop(trackId);
    if (row?.phase !== 'completed' && row?.phase !== 'done' && row?.phase !== 'failed') return;
    const cancel = scheduler.after(holdMs(row.phase), () => {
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
    signOut: () => {
      account.hasLeft = true;
      isCutOff = false;
      send({ type: 'signedOut' });
      account = { hasLeft: false };
    },
  };
}
