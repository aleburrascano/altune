export interface Scheduler {
  after(ms: number, run: () => void): () => void;
}

interface Lifetime<Key extends string> {
  readonly after: (key: Key, ms: number, run: () => void) => void;
  readonly has: (key: Key) => boolean;
  readonly stop: (key: Key) => void;
  readonly end: () => void;
}

const browserScheduler: Scheduler = {
  after: (ms, run) => {
    const handle = setTimeout(run, ms);
    return () => {
      clearTimeout(handle);
    };
  },
};

export function startLifetime<Key extends string>(
  scheduler: Scheduler = browserScheduler,
): Lifetime<Key> {
  const cancels = new Map<Key, () => void>();

  function stop(key: Key): void {
    cancels.get(key)?.();
    cancels.delete(key);
  }

  return {
    after: (key, ms, run) => {
      stop(key);
      const cancel = scheduler.after(ms, () => {
        cancels.delete(key);
        run();
      });
      cancels.set(key, cancel);
    },
    has: (key) => cancels.has(key),
    stop,
    end: () => {
      for (const key of [...cancels.keys()]) stop(key);
    },
  };
}
