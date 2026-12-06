import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { startDeadline } from '@shared/timing';

const DEADLINE_MS = 1000;
const JUST_BEFORE_DEADLINE_MS = DEADLINE_MS - 1;
const LONG_AFTER_DEADLINE_MS = 5000;

describe('startDeadline', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('aborts its signal when the time is up and not a moment before', () => {
    const deadline = startDeadline(undefined, DEADLINE_MS);

    vi.advanceTimersByTime(JUST_BEFORE_DEADLINE_MS);
    expect(deadline.signal.aborted).toBe(false);

    vi.advanceTimersByTime(1);
    expect(deadline.signal.aborted).toBe(true);
  });

  it('never aborts once released, and leaves no timer running', () => {
    const deadline = startDeadline(undefined, DEADLINE_MS);

    deadline.release();
    vi.advanceTimersByTime(LONG_AFTER_DEADLINE_MS);

    expect(deadline.signal.aborted).toBe(false);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('aborts when the caller aborts first', () => {
    const caller = new AbortController();
    const deadline = startDeadline(caller.signal, DEADLINE_MS);

    caller.abort();

    expect(deadline.signal.aborted).toBe(true);
  });

  it('is already aborted when the caller was aborted before it started', () => {
    const caller = new AbortController();
    caller.abort();

    expect(startDeadline(caller.signal, DEADLINE_MS).signal.aborted).toBe(true);
  });

  it('stops listening to the caller once released', () => {
    const caller = new AbortController();
    const deadline = startDeadline(caller.signal, DEADLINE_MS);

    deadline.release();
    caller.abort();

    expect(deadline.signal.aborted).toBe(false);
  });
});
