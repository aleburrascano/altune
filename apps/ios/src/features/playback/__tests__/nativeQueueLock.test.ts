import { instanceOrFail } from '@testing/typedDoubles';
import {
  createNativeQueueLock,
  NativeQueueTimeoutError,
  type Fence,
  type NativeQueueLock,
} from '@features/playback/adapters/native/nativeQueueLock';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { resolveAfter } from '@testing/delays';
import { flushPromises } from '@testing/flushPromises';

const NATIVE_QUEUE_OP_TIMEOUT_MS = 15_000;
const JUST_BEFORE_TIMEOUT_MS = 500;

interface Deferred<T> {
  promise: Promise<T>;
  resolve: (v: T) => void;
  reject: (e: unknown) => void;
}

function deferred<T>(): Deferred<T> {
  let resolve!: (v: T) => void;
  let reject!: (e: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

let lock: NativeQueueLock;

beforeEach(() => {
  lock = createNativeQueueLock();
});

function withNativeQueue<T>(op: (fence: Fence) => Promise<T>): Promise<T> {
  return lock.run(op);
}

function onNativeQueueTimeout(listener: () => void): () => void {
  return lock.onTimeout(listener);
}

const flush = flushPromises;
const SECOND_OP_DURATION_MS = 1_000;

const TIMED_OUT_PATTERN = /timed out/;

describe('withNativeQueue — serialising native queue operations', () => {
  it('holds the second operation until the first one settles', async () => {
    const gate = deferred<void>();
    const order: string[] = [];

    const first = withNativeQueue(async () => {
      order.push('first-start');
      await gate.promise;
      order.push('first-end');
    });
    const second = withNativeQueue(async () => {
      order.push('second-start');
    });

    await flush();
    expect(order).toEqual(['first-start']);

    gate.resolve();
    await Promise.all([first, second]);

    expect(order).toEqual(['first-start', 'first-end', 'second-start']);
  });

  it('runs the next operation even after the previous one rejects', async () => {
    const order: string[] = [];

    const failing = withNativeQueue(async () => {
      order.push('failing');
      throw new Error('native reset failed');
    });

    await expect(failing).rejects.toThrow('native reset failed');

    await withNativeQueue(async () => {
      order.push('after');
    });

    expect(order).toEqual(['failing', 'after']);
  });

  it('keeps a rejecting operation before the one queued behind it', async () => {
    const order: string[] = [];

    const failing = withNativeQueue(async () => {
      order.push('failing');
      throw new Error('boom');
    });
    const next = withNativeQueue(async () => {
      order.push('next');
    });

    await Promise.allSettled([failing, next]);

    expect(order).toEqual(['failing', 'next']);
  });

  it('resolves each caller with its own operation result', async () => {
    const a = await withNativeQueue(async () => 'a');
    const b = await withNativeQueue(async () => 'b');

    expect(a).toBe('a');
    expect(b).toBe('b');
  });

  describe('when a native op never settles', () => {
    beforeEach(() => jest.useFakeTimers());
    afterEach(() => jest.useRealTimers());

    it('times the hung op out and still runs the operation queued behind it', async () => {
      const order: string[] = [];

      const hung = withNativeQueue(() => new Promise<void>(() => {}));
      const hungOutcome = hung.catch((err: unknown) => err);
      const next = withNativeQueue(async () => {
        order.push('next');
        return 'ran';
      });

      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS - 1);
      expect(order).toEqual([]);

      await jest.advanceTimersByTimeAsync(1);

      const err = await hungOutcome;
      expect(err).toBeInstanceOf(NativeQueueTimeoutError);
      expect(instanceOrFail(err, Error).message).toMatch(TIMED_OUT_PATTERN);
      await expect(next).resolves.toBe('ran');
      expect(order).toEqual(['next']);
    });

    it('starts each op budget when it begins running, not when it was queued', async () => {
      const gate = deferred<void>();
      const first = withNativeQueue(() => gate.promise);
      const second = withNativeQueue(() => resolveAfter(SECOND_OP_DURATION_MS, 'second'));

      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS - JUST_BEFORE_TIMEOUT_MS);
      gate.resolve();
      await first;

      await jest.advanceTimersByTimeAsync(SECOND_OP_DURATION_MS);
      await expect(second).resolves.toBe('second');
    });

    it('warns about a late rejection from a timed-out op without an unhandled rejection', async () => {
      const logged = recordLogs();
      const late = deferred<void>();
      const hung = withNativeQueue(() => late.promise);
      const hungOutcome = hung.catch((err: unknown) => err);

      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      expect(await hungOutcome).toBeInstanceOf(NativeQueueTimeoutError);

      late.reject(new Error('bridge finally failed'));
      await expect(withNativeQueue(async () => 'after')).resolves.toBe('after');

      expect(logged.warnings[0]?.[0]).toBe(
        '[playback] native queue operation failed after its deadline',
      );
      expect(logged.text()).toContain('bridge finally failed');
    });

    it('does not warn about a rejection that arrives before the deadline', async () => {
      const logged = recordLogs();

      await expect(
        withNativeQueue(() => Promise.reject(new Error('failed in time'))),
      ).rejects.toThrow('failed in time');

      expect(logged.warnings).toEqual([]);
    });

    it('clears the deadline once an op settles in time', async () => {
      await withNativeQueue(async () => 'quick');
      expect(jest.getTimerCount()).toBe(0);
    });
  });
});

describe('withNativeQueue — fencing an op that outlived its deadline', () => {
  beforeEach(() => jest.useFakeTimers());
  afterEach(() => jest.useRealTimers());

  it('throws from the late fence, makes no further calls, then runs the next op and the listener once', async () => {
    const stall = deferred<void>();
    const calls: string[] = [];
    const listener = jest.fn(() => calls.push('listener'));
    const unsubscribe = onNativeQueueTimeout(listener);

    const late = withNativeQueue(async (fence) => {
      calls.push('first-call');
      await stall.promise;
      fence();
      calls.push('late-call');
    });
    const lateOutcome = late.catch((err: unknown) => err);
    const next = withNativeQueue(async () => {
      calls.push('next');
    });

    await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
    await next;
    stall.resolve();
    await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
    unsubscribe();

    expect(await lateOutcome).toBeInstanceOf(NativeQueueTimeoutError);
    expect(calls).toEqual(['first-call', 'listener', 'next']);
    expect(listener).toHaveBeenCalledTimes(1);
  });

  it('lets the fence pass before the deadline', async () => {
    const result = await withNativeQueue(async (fence) => {
      fence();
      return 'in time';
    });

    expect(result).toBe('in time');
  });

  it('logs a failing listener as a redacted failure, not the raw error, and still runs the next listener', async () => {
    const logs = recordLogs();
    const next = jest.fn();
    const unsubscribeFailing = onNativeQueueTimeout(() => {
      throw new Error('listener secret');
    });
    const unsubscribeNext = onNativeQueueTimeout(next);

    const hung = withNativeQueue(() => new Promise<void>(() => {}));
    const hungOutcome = hung.catch((err: unknown) => err);
    await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
    await hungOutcome;
    unsubscribeFailing();
    unsubscribeNext();

    expect(next).toHaveBeenCalledTimes(1);
    expect(logs.warnings).toEqual([
      [
        '[playback] native queue timeout listener failed',
        { error: { kind: 'unknown', message: 'listener secret' } },
      ],
    ]);
  });

  it('does not run an unsubscribed listener', async () => {
    const listener = jest.fn();
    onNativeQueueTimeout(listener)();

    const hung = withNativeQueue(() => new Promise<void>(() => {}));
    const hungOutcome = hung.catch((err: unknown) => err);
    await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
    await hungOutcome;

    expect(listener).not.toHaveBeenCalled();
  });
});
