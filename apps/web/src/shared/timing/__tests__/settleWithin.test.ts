import { settleWithin } from '@shared/timing';
import { deferred } from '@testing/fakeAuthSource';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const LIMIT_MS = 1000;

describe('settleWithin', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('settles when the work does, before the limit', async () => {
    const work = deferred<void>();
    let settled = false;
    void settleWithin(work.promise, LIMIT_MS).then(() => {
      settled = true;
    });

    await vi.advanceTimersByTimeAsync(LIMIT_MS - 1);
    expect(settled).toBe(false);
    work.resolve();
    await vi.advanceTimersByTimeAsync(0);

    expect(settled).toBe(true);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('settles at the limit when the work never does', async () => {
    let settled = false;
    void settleWithin(deferred<void>().promise, LIMIT_MS).then(() => {
      settled = true;
    });

    await vi.advanceTimersByTimeAsync(LIMIT_MS);

    expect(settled).toBe(true);
  });

  it('settles when the work fails, and does not throw', async () => {
    await expect(
      settleWithin(Promise.reject(new Error('down')), LIMIT_MS),
    ).resolves.toBeUndefined();
  });
});
