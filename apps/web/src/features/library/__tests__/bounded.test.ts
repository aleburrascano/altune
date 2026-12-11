import { BULK_DELETE_CONCURRENCY, settleBounded } from '@features/library/core/bounded';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const TEN = Array.from({ length: 10 }, (_, at) => at);
const EVERY_THIRD = 3;

function fails(item: number): boolean {
  return item % EVERY_THIRD === 0;
}

describe('bounded settling', () => {
  it('never has more than the limit in flight, and still runs every item', async () => {
    let inFlight = 0;
    let peak = 0;
    const release: (() => void)[] = [];
    const ran: number[] = [];

    const done = settleBounded(TEN, BULK_DELETE_CONCURRENCY, (item) => {
      inFlight += 1;
      peak = Math.max(peak, inFlight);
      ran.push(item);
      return new Promise<void>((resolve) => {
        release.push(() => {
          inFlight -= 1;
          resolve();
        });
      });
    });
    await flushPromises();
    expect(ran).toHaveLength(BULK_DELETE_CONCURRENCY);

    while (ran.length < TEN.length || inFlight > 0) {
      release.shift()?.();
      await flushPromises();
    }
    const outcomes = await done;

    expect(peak).toBe(BULK_DELETE_CONCURRENCY);
    expect(ran).toEqual(TEN);
    expect(outcomes.every((outcome) => outcome.status === 'fulfilled')).toBe(true);
  });

  it('reports each failure at its own position and keeps going', async () => {
    const outcomes = await settleBounded(TEN, BULK_DELETE_CONCURRENCY, (item) =>
      fails(item) ? Promise.reject(new Error(`no ${String(item)}`)) : Promise.resolve(),
    );

    expect(outcomes.map((outcome) => outcome.status === 'rejected')).toEqual(TEN.map(fails));
  });

  it('settles at once with nothing to do', async () => {
    expect(await settleBounded([], BULK_DELETE_CONCURRENCY, () => Promise.resolve())).toEqual([]);
  });
});
