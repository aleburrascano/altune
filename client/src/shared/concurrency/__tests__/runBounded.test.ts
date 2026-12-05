import { runBounded } from '@shared/concurrency';

const limit = 4;
const BATCH_SIZE = 20;
const MAX_FLUSH_ROUNDS = 50;
const THREE_ITEMS = 3;
const THIRD_INDEX = 2;
const PAIR = 2;

function numbered(count: number): number[] {
  return Array.from({ length: count }, (_, i) => i);
}

describe('runBounded', () => {
  interface Deferred {
    resolve: () => void;
    reject: (e: unknown) => void;
  }

  function tracker() {
    let active = 0;
    let maxConcurrent = 0;
    const started: number[] = [];
    const pending: Deferred[] = [];
    function worker(n: number): Promise<void> {
      active += 1;
      maxConcurrent = Math.max(maxConcurrent, active);
      started.push(n);
      return new Promise<void>((resolve, reject) => {
        pending.push({
          resolve: () => {
            active -= 1;
            resolve();
          },
          reject: (e) => {
            active -= 1;
            reject(e);
          },
        });
      });
    }
    return {
      worker,
      started,
      pending,
      get maxConcurrent() {
        return maxConcurrent;
      },
    };
  }

  async function flush(): Promise<void> {
    await Promise.resolve();
    await Promise.resolve();
  }

  it('never runs more than the limit of workers at once, yet processes every item', async () => {
    const t = tracker();
    const items = numbered(BATCH_SIZE);

    const done = runBounded(items, limit, t.worker);

    expect(t.started).toHaveLength(limit);
    for (let guard = 0; guard < MAX_FLUSH_ROUNDS && t.pending.length > 0; guard += 1) {
      t.pending.splice(0).forEach((d) => d.resolve());
      await flush();
    }
    await done;

    expect(t.started).toHaveLength(BATCH_SIZE);
    expect(t.maxConcurrent).toBe(limit);
  });

  it('lets a rejected worker not abort its siblings, and reports which item failed', async () => {
    const t = tracker();
    const items = numbered(THREE_ITEMS);

    const done = runBounded(items, THREE_ITEMS, t.worker);
    expect(t.pending).toHaveLength(THREE_ITEMS);

    t.pending[1]!.reject(new Error('save failed'));
    t.pending[0]!.resolve();
    t.pending[2]!.resolve();
    await flush();

    await expect(done).resolves.toEqual({ succeeded: [0, THIRD_INDEX], failed: [1] });
    expect(t.started).toEqual(numbered(THREE_ITEMS));
  });

  it('caps at the item count when there are fewer items than the limit', async () => {
    const t = tracker();

    const done = runBounded(numbered(PAIR), limit, t.worker);
    expect(t.started).toHaveLength(PAIR);

    t.pending.splice(0).forEach((d) => d.resolve());
    await flush();
    await done;

    expect(t.maxConcurrent).toBe(PAIR);
  });

  it('resolves empty and never calls the worker for 0 items', async () => {
    const t = tracker();

    await expect(runBounded([], limit, t.worker)).resolves.toEqual({ succeeded: [], failed: [] });

    expect(t.started).toEqual([]);
  });

  it('runs the worker exactly once for 1 item with limit 4', async () => {
    const t = tracker();

    const done = runBounded([0], limit, t.worker);
    t.pending.splice(0).forEach((d) => d.resolve());
    await flush();
    await done;

    expect(t.started).toEqual([0]);
  });

  it('stops taking items once shouldContinue turns false', async () => {
    const t = tracker();
    let calls = 0;
    function shouldContinue(): boolean {
      calls += 1;
      return calls === 1;
    }
    const items = numbered(THREE_ITEMS);

    const done = runBounded(items, 1, t.worker, shouldContinue);
    t.pending.splice(0).forEach((d) => d.resolve());
    await flush();

    await expect(done).resolves.toEqual({ succeeded: [0], failed: [] });
    expect(t.started).toEqual([0]);
  });
});
