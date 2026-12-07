import { EMPTY_LIFECYCLE, nextLifecycle } from '@features/download/core/lifecycle';
import type { LifecycleEvent, TimerCommand } from '@features/download/core/lifecycle';
import type { StreamState } from '@features/download/core/stream';
import type { DownloadsState, Scheduler } from '@features/download/ports/downloadPorts';

export interface DownloadsStore {
  getState(): DownloadsState;
  subscribe(listener: () => void): () => void;
  send(event: LifecycleEvent): void;
  setStream(stream: StreamState): void;
  reset(): void;
}

const INITIAL: DownloadsState = { lifecycle: EMPTY_LIFECYCLE, stream: 'connecting' };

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

  function send(event: LifecycleEvent): void {
    const step = nextLifecycle(state.lifecycle, event);
    if (step === null) return;
    step.commands.forEach(run);
    publish({ ...state, lifecycle: step.state });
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
    setStream: (stream) => {
      if (stream !== state.stream) publish({ ...state, stream });
    },
    reset: () => {
      send({ type: 'signedOut' });
      publish(INITIAL);
    },
  };
}
