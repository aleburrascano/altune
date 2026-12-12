import { flushPromises } from '@testing/flushPromises';

interface Task {
  readonly dueMs: number;
  readonly run: () => void;
  cancelled: boolean;
}

export interface ManualTime {
  readonly clock: {
    now(): number;
    monotonicNow(): number;
    random(): number;
    newId(): string;
  };
  readonly scheduler: { after(ms: number, run: () => void): () => void };
  setRandom(value: number): void;
  advanceTo(ms: number): Promise<void>;
  advanceBy(ms: number): Promise<void>;
  pending(): number;
}

export function manualTime(startMs = 0): ManualTime {
  let nowMs = startMs;
  let random = 0;
  let ids = 0;
  const tasks: Task[] = [];

  function nextDue(limitMs: number): Task | undefined {
    return tasks
      .filter((task) => !task.cancelled && task.dueMs <= limitMs)
      .sort((a, b) => a.dueMs - b.dueMs)[0];
  }

  async function advanceTo(ms: number): Promise<void> {
    let task = nextDue(ms);
    while (task !== undefined) {
      nowMs = Math.max(nowMs, task.dueMs);
      task.cancelled = true;
      task.run();
      await flushPromises();
      task = nextDue(ms);
    }
    nowMs = Math.max(nowMs, ms);
    await flushPromises();
  }

  return {
    clock: {
      now: () => nowMs,
      monotonicNow: () => nowMs,
      random: () => random,
      newId: () => {
        ids += 1;
        return `id-${String(ids)}`;
      },
    },
    scheduler: {
      after: (ms, run) => {
        const task: Task = { dueMs: nowMs + ms, run, cancelled: false };
        tasks.push(task);
        return () => {
          task.cancelled = true;
        };
      },
    },
    setRandom: (value) => {
      random = value;
    },
    advanceTo,
    advanceBy: (ms) => advanceTo(nowMs + ms),
    pending: () => tasks.filter((task) => !task.cancelled).length,
  };
}
