import { monotonicNow, wallNow } from '@shared/timing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const ONE_MINUTE_MS = 60_000;
const ONE_DAY_MS = 86_400_000;
const FIXED_INSTANT_MS = Date.parse('2026-12-06T12:00:00Z');

describe('monotonicNow', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(FIXED_INSTANT_MS);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('moves with elapsed time', () => {
    const before = monotonicNow();

    vi.advanceTimersByTime(ONE_MINUTE_MS);

    expect(monotonicNow() - before).toBe(ONE_MINUTE_MS);
  });

  it('does not move when the wall clock is set forward or back', () => {
    const before = monotonicNow();

    vi.setSystemTime(FIXED_INSTANT_MS + ONE_DAY_MS);
    expect(monotonicNow()).toBe(before);
    expect(wallNow()).toBe(FIXED_INSTANT_MS + ONE_DAY_MS);

    vi.setSystemTime(FIXED_INSTANT_MS - ONE_DAY_MS);
    expect(monotonicNow()).toBe(before);
  });
});
