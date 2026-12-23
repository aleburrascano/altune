import type {
  LifecycleEvent,
  LifecycleState,
  Row,
  TimerCommand,
} from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, holdMs, nextLifecycle, rowOf } from '@features/download/core/lifecycle';
import type { PartList } from '@features/download/core/partList';
import { unlistedOf } from '@features/download/core/partList';
import type { DownloadsState, ShownDownload } from '@features/download/core/shownDownloads';
import { shownDownloads, shownState } from '@features/download/core/shownDownloads';
import type { DownloadLog } from '@features/download/ports/downloadPorts';
import { createCountdown } from '@features/download/shell/countdown';
import { createListeners } from '@features/download/shell/listeners';
import type { Scheduler } from '@shared/lifetime';
import { startLifetime } from '@shared/lifetime';

export interface DownloadsStore {
  readonly getState: () => LifecycleState;
  readonly getShown: () => DownloadsState;
  readonly subscribe: (listener: () => void) => () => void;
  readonly send: (event: LifecycleEvent) => boolean;
  readonly setCutOff: (isCutOff: boolean) => void;
  readonly getPartList: () => PartList | null;
  readonly setPartList: (part: PartList | null) => void;
  readonly signOut: () => void;
}

interface DownloadsStoreDeps {
  readonly scheduler?: Scheduler | undefined;
  readonly now: () => number;
  readonly log: DownloadLog;
}

export function createDownloadsStore({ scheduler, now, log }: DownloadsStoreDeps): DownloadsStore {
  let state = EMPTY_LIFECYCLE;
  let isCutOff = false;
  let partList: PartList | null = null;
  let shown = shownState([], isCutOff, now());
  const listeners = createListeners(log);
  const life = startLifetime(scheduler);
  const countdown = createCountdown({
    scheduler,
    onSecond: () => {
      publish(shown.items);
    },
  });

  function publish(items: readonly ShownDownload[]): void {
    shown = shownState(items, isCutOff, now(), unlistedOf(state, partList));
    countdown.follow(shown);
    listeners.tellAll();
  }

  function start(trackId: string, row: Row | undefined): void {
    life.stop(trackId);
    if (row?.phase !== 'completed' && row?.phase !== 'done') return;
    life.after(trackId, holdMs(row.phase), () => {
      send({ type: 'timer', trackId });
    });
  }

  function run(command: TimerCommand): void {
    switch (command.kind) {
      case 'start':
        start(command.trackId, rowOf(state, command.trackId));
        return;
      case 'stop':
        life.stop(command.trackId);
        return;
      case 'stopAll':
        life.end();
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

  function setPartList(next: PartList | null): void {
    if (next === partList) return;
    partList = next;
    publish(shown.items);
  }

  return {
    getState: () => state,
    getShown: () => shown,
    subscribe: listeners.subscribe,
    send,
    setCutOff,
    getPartList: () => partList,
    setPartList,
    signOut: () => {
      listeners.whileSigningOut(() => {
        isCutOff = false;
        partList = null;
        send({ type: 'signedOut' });
      });
    },
  };
}
