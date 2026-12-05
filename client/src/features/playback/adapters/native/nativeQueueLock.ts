import { warnPlayback } from '@features/playback/core/errors';
import { withDeadline } from '@shared/timing';

const NATIVE_QUEUE_OP_TIMEOUT_MS = 15_000;
const MS_PER_SECOND = 1000;

export class NativeQueueTimeoutError extends Error {
  constructor(timeoutMs: number) {
    super(`Playback command timed out after ${timeoutMs / MS_PER_SECOND}s`);
    this.name = 'NativeQueueTimeoutError';
  }
}

export type Fence = () => void;

export interface NativeQueueLock {
  run<T>(op: (fence: Fence) => Promise<T>): Promise<T>;
  onTimeout(listener: () => void): () => void;
}

interface DeadlineState {
  hasExpired: boolean;
}

function fenceOf(state: DeadlineState): Fence {
  return () => {
    if (state.hasExpired) throw new NativeQueueTimeoutError(NATIVE_QUEUE_OP_TIMEOUT_MS);
  };
}

function advanceChain(): void {}

export function createNativeQueueLock(): NativeQueueLock {
  let chain: Promise<unknown> = Promise.resolve();
  const timeoutListeners = new Set<() => void>();

  function notifyTimeoutListeners(): void {
    for (const listener of timeoutListeners) {
      try {
        listener();
      } catch (err) {
        warnPlayback('native queue timeout listener failed', {}, err);
      }
    }
  }

  function runWithinDeadline<T>(op: (fence: Fence) => Promise<T>): Promise<T> {
    const state: DeadlineState = { hasExpired: false };
    const pending = new Promise<T>((resolve) => resolve(op(fenceOf(state))));
    return withDeadline(pending, NATIVE_QUEUE_OP_TIMEOUT_MS, {
      onExpire: () => {
        state.hasExpired = true;
        notifyTimeoutListeners();
        return new NativeQueueTimeoutError(NATIVE_QUEUE_OP_TIMEOUT_MS);
      },
      onLate: (err) => warnPlayback('native queue operation failed after its deadline', {}, err),
    });
  }

  function run<T>(op: (fence: Fence) => Promise<T>): Promise<T> {
    function start(): Promise<T> {
      return runWithinDeadline(op);
    }
    const next = chain.then(start, start);
    chain = next.then(advanceChain, advanceChain);
    return next;
  }

  function onTimeout(listener: () => void): () => void {
    timeoutListeners.add(listener);
    return () => timeoutListeners.delete(listener);
  }

  return { run, onTimeout };
}
