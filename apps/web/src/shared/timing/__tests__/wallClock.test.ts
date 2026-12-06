import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { wallNow } from '@shared/timing';

const FIXED_INSTANT_MS = Date.parse('2026-12-06T12:00:00Z');
const ONE_MINUTE_MS = 60_000;

describe('wallNow', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(FIXED_INSTANT_MS);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('reads the system clock in milliseconds', () => {
    expect(wallNow()).toBe(FIXED_INSTANT_MS);
  });

  it('moves with the clock', () => {
    vi.advanceTimersByTime(ONE_MINUTE_MS);

    expect(wallNow()).toBe(FIXED_INSTANT_MS + ONE_MINUTE_MS);
  });
});
