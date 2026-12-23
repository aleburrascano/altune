import { beginAppOpened, beginSigninSubmitted } from '@generated/events.generated';
import { ApiError, NetworkFailure } from '@shared/failure';
import type { Telemetry } from '@shared/telemetry';
import { createTelemetry } from '@shared/telemetry';
import type { WireEvent } from '@shared/telemetry/core/events';
import type { OutboxEntry } from '@shared/telemetry/core/outbox';
import {
  BATCH_SIZE,
  FLUSH_DELAY_MS,
  MAX_ENTRIES,
  SAVE_DELAY_MS,
} from '@shared/telemetry/core/outbox';
import { flushPromises } from '@testing/flushPromises';
import { manualTime } from '@testing/manualTime';
import { describe, expect, it } from 'vitest';

const FIRST_RETRY_MS = 1_000;
const SECOND_RETRY_MS = 2_000;
const BAD_REQUEST = 400;
const UNAUTHORIZED = 401;
const FIVE_MINUTES_MS = 300_000;
const SERVER_ERROR = 500;
const BURST = 12;
const OVERFLOW = 10;
const OVER_THE_CAP = MAX_ENTRIES + OVERFLOW;
const SAVES_AFTER_HIDE = 2;
const HALF = 0.5;

interface Rig {
  readonly telemetry: Telemetry;
  readonly sent: WireEvent[];
  readonly accesses: string[];
  readonly saves: () => number;
  readonly stored: () => readonly OutboxEntry[];
  readonly warnings: string[];
  readonly peak: () => number;
  readonly time: ReturnType<typeof manualTime>;
  failWith(error: Error | null): void;
  hide(): void;
  show(): void;
}

function rig(preloaded: readonly OutboxEntry[] = []): Rig {
  const time = manualTime();
  const sent: WireEvent[] = [];
  const accesses: string[] = [];
  const warnings: string[] = [];
  const hidden: (() => void)[] = [];
  const visible: (() => void)[] = [];
  let saveCount = 0;
  let saved: readonly OutboxEntry[] = preloaded;
  let failure: Error | null = null;
  let inFlight = 0;
  let peak = 0;
  const telemetry = createTelemetry({
    clock: time.clock,
    scheduler: time.scheduler,
    appVersion: 'web-test',
    log: { warn: (message) => warnings.push(message) },
    store: {
      load: () => [...saved],
      save: (entries) => {
        saveCount += 1;
        saved = entries;
      },
    },
    lifecycle: {
      onHidden: (listener) => {
        hidden.push(listener);
        return () => undefined;
      },
      onVisible: (listener) => {
        visible.push(listener);
        return () => undefined;
      },
    },
    sender: {
      send: async (event, access) => {
        inFlight += 1;
        peak = Math.max(peak, inFlight);
        await flushPromises();
        inFlight -= 1;
        if (failure !== null) throw failure;
        sent.push(event);
        accesses.push(access);
      },
    },
  });
  return {
    telemetry,
    sent,
    accesses,
    saves: () => saveCount,
    warnings,
    time,
    stored: () => saved,
    peak: () => peak,
    failWith: (error) => {
      failure = error;
    },
    hide: () => {
      hidden.forEach((listener) => {
        listener();
      });
    },
    show: () => {
      visible.forEach((listener) => {
        listener();
      });
    },
  };
}

describe('the telemetry outbox', () => {
  it('waits a moment so a burst leaves together, then sends the event with its envelope', async () => {
    const { telemetry, sent, time } = rig();
    telemetry.setOwner('user-1');
    telemetry.recordScreenView('search');

    await time.advanceBy(FLUSH_DELAY_MS - 1);
    expect(sent).toHaveLength(0);

    await time.advanceBy(1);
    expect(sent).toHaveLength(1);
    expect(sent[0]).toMatchObject({
      type: 'screen_view',
      event_id: 'id-1',
      client_occurred_at: new Date(0).toISOString(),
      payload: { route: '/search', screen: 'search' },
    });
    expect(sent[0]?.payload?.session_id).toEqual(expect.any(String));
  });

  it('sends a burst in batches that go out together, oldest first, and empties the store', async () => {
    const { telemetry, sent, stored, peak, time } = rig();
    telemetry.setOwner('user-1');
    for (let index = 0; index < BURST; index += 1) telemetry.recordScreenView('search');

    await time.advanceBy(FLUSH_DELAY_MS);
    await telemetry.flush();
    await time.advanceBy(SAVE_DELAY_MS);

    expect(sent.map((event) => event.event_id)).toEqual(
      Array.from({ length: BURST }, (_unused, index) => `id-${String(index + 1)}`),
    );
    expect(peak()).toBe(BATCH_SIZE);
    expect(stored()).toEqual([]);
  });

  it('keeps an event while the connection is down, then retries after a growing wait', async () => {
    const { telemetry, sent, stored, time, failWith } = rig();
    telemetry.setOwner('user-1');
    failWith(new NetworkFailure('unreachable', 'offline'));
    telemetry.recordScreenView('search');

    await time.advanceBy(FLUSH_DELAY_MS);
    expect(stored()).toHaveLength(1);

    await time.advanceBy(FIRST_RETRY_MS);
    expect(stored()).toHaveLength(1);

    failWith(null);
    await time.advanceBy(SECOND_RETRY_MS);
    await time.advanceBy(SAVE_DELAY_MS);
    expect(sent).toHaveLength(1);
    expect(stored()).toEqual([]);
  });

  it('keeps an event the server could not take and says when it will try again', async () => {
    const { telemetry, stored, time, failWith, warnings } = rig();
    telemetry.setOwner('user-1');
    failWith(new ApiError(SERVER_ERROR, 'down', undefined));
    telemetry.recordScreenView('search');
    await time.advanceBy(FLUSH_DELAY_MS);

    expect(stored()).toHaveLength(1);
    expect(warnings.some((line) => line.includes(`retry 1 in ${String(FIRST_RETRY_MS)}ms`))).toBe(
      true,
    );
  });

  it('retries an event made with no signed-in user at a growing wait, then drops it at sign-in', async () => {
    const { telemetry, sent, stored, time, failWith, warnings } = rig();
    failWith(new ApiError(UNAUTHORIZED, 'no session', undefined));
    telemetry.recordScreenView('search');
    await time.advanceBy(FLUSH_DELAY_MS);
    await time.advanceBy(FIRST_RETRY_MS);
    await time.advanceBy(SECOND_RETRY_MS);

    const waits = warnings.filter((line) => line.includes('retry'));
    expect(waits.some((line) => line.includes(`retry 1 in ${String(FIRST_RETRY_MS)}ms`))).toBe(
      true,
    );
    expect(waits.some((line) => line.includes(`retry 2 in ${String(SECOND_RETRY_MS)}ms`))).toBe(
      true,
    );
    expect(stored()).toHaveLength(1);

    failWith(null);
    telemetry.setOwner('user-1');
    await time.advanceBy(SAVE_DELAY_MS);
    expect(stored()).toEqual([]);
    await time.advanceBy(FIVE_MINUTES_MS);
    expect(sent).toEqual([]);
  });

  it('drops an event the server refuses for good, and keeps going', async () => {
    const { telemetry, sent, stored, time, failWith } = rig();
    telemetry.setOwner('user-1');
    failWith(new ApiError(BAD_REQUEST, 'bad', undefined));
    telemetry.recordScreenView('search');
    await time.advanceBy(FLUSH_DELAY_MS);
    await time.advanceBy(SAVE_DELAY_MS);

    expect(stored()).toEqual([]);
    failWith(null);
    telemetry.recordScreenView('library');
    await time.advanceBy(FLUSH_DELAY_MS);
    expect(sent.map((event) => event.payload?.screen)).toEqual(['library']);
  });

  it('holds at most the capped number of events', async () => {
    const { telemetry, stored, failWith, time } = rig();
    telemetry.setOwner('user-1');
    failWith(new NetworkFailure('unreachable', 'offline'));
    for (let index = 0; index < OVER_THE_CAP; index += 1) {
      telemetry.recordScreenView('search');
    }
    await time.advanceBy(SAVE_DELAY_MS);
    expect(stored()).toHaveLength(MAX_ENTRIES);
    expect(stored()[0]?.event.event_id).toBe(`id-${String(OVER_THE_CAP - MAX_ENTRIES + 1)}`);
  });

  it('sends what a closed page left behind, but only for the signed-in user', async () => {
    const first = rig();
    first.failWith(new NetworkFailure('unreachable', 'offline'));
    first.telemetry.setOwner('user-1');
    first.telemetry.recordScreenView('track');
    first.hide();
    const left = first.stored();

    const second = rig(left);
    second.telemetry.setOwner('user-2');
    second.telemetry.recordScreenView('album');
    await second.time.advanceBy(FLUSH_DELAY_MS);
    expect(second.sent.map((event) => event.payload?.screen)).toEqual(['album']);

    const third = rig(left);
    third.telemetry.setOwner('user-1');
    await third.telemetry.flush();
    expect(third.sent.map((event) => event.payload?.screen)).toEqual(['track']);
  });

  it('flushes at once when the page is hidden and when it comes back', async () => {
    const { telemetry, sent, hide, show, time, failWith } = rig();
    telemetry.setOwner('user-1');
    telemetry.recordScreenView('home');
    hide();
    await flushPromises();
    expect(sent).toHaveLength(1);

    failWith(new ApiError(SERVER_ERROR, 'down', undefined));
    telemetry.recordScreenView('search');
    await time.advanceBy(FLUSH_DELAY_MS);
    failWith(null);
    await time.advanceBy(FIRST_RETRY_MS);
    telemetry.recordScreenView('library');
    show();
    await flushPromises();
    expect(sent.map((event) => event.payload?.screen)).toEqual(['home', 'search', 'library']);
  });

  it('forgets everything and starts a new session on sign-out', async () => {
    const { telemetry, sent, stored, time, failWith } = rig();
    telemetry.setOwner('user-1');
    failWith(new NetworkFailure('unreachable', 'offline'));
    telemetry.recordScreenView('home');
    await time.advanceBy(SAVE_DELAY_MS);
    const before = stored()[0]?.event.payload?.session_id;

    await time.advanceBy(1);
    time.setRandom(HALF);
    telemetry.signOut();
    expect(stored()).toEqual([]);

    failWith(null);
    telemetry.setOwner('user-2');
    telemetry.recordScreenView('settings');
    await time.advanceBy(FLUSH_DELAY_MS);
    expect(sent[0]?.payload?.session_id).not.toBe(before);
  });

  it('writes a burst to the store once a second, and at once when the page is hidden', async () => {
    const { telemetry, saves, stored, time, hide, failWith } = rig();
    telemetry.setOwner('user-1');
    failWith(new NetworkFailure('unreachable', 'offline'));
    for (let index = 0; index < BURST; index += 1) telemetry.recordScreenView('search');
    expect(saves()).toBe(0);

    await time.advanceBy(SAVE_DELAY_MS);
    expect(saves()).toBe(1);
    expect(stored()).toHaveLength(BURST);

    telemetry.recordScreenView('library');
    expect(saves()).toBe(1);
    hide();
    expect(saves()).toBe(SAVES_AFTER_HIDE);
    expect(stored()).toHaveLength(BURST + 1);
  });

  it('sends an event with no session to the open path with no session id, whoever is signed in', async () => {
    const { telemetry, sent, accesses, time } = rig();
    telemetry.setOwner('user-1');
    telemetry.record(beginSigninSubmitted(telemetry.journeyEnv).event);
    telemetry.recordScreenView('sign_in');
    telemetry.recordScreenView('search');
    await time.advanceBy(FLUSH_DELAY_MS);

    expect(sent.map((event) => event.type)).toEqual([
      'signin_submitted',
      'screen_view',
      'screen_view',
    ]);
    expect(accesses).toEqual(['open', 'open', 'signed_in']);
    expect(sent[0]?.payload?.session_id).toBeUndefined();
    expect(sent[1]?.payload).toEqual({ route: '/sign-in', screen: 'sign_in' });
    expect(sent[2]?.payload?.session_id).toEqual(expect.any(String));
  });

  it('sends an event with no session before anyone is known, and keeps it when a person signs in or out', async () => {
    const { telemetry, sent, accesses, stored, time, failWith } = rig();
    failWith(new NetworkFailure('unreachable', 'offline'));
    telemetry.recordScreenView('sign_in');
    telemetry.setOwner('user-1');
    telemetry.recordScreenView('home');
    telemetry.signOut();
    await time.advanceBy(SAVE_DELAY_MS);
    expect(stored().map((entry) => entry.event.payload?.screen)).toEqual(['sign_in']);

    failWith(null);
    await telemetry.flush();
    expect(sent.map((event) => event.payload?.screen)).toEqual(['sign_in']);
    expect(accesses).toEqual(['open']);
  });

  it('keeps the app opening made before anyone is known when the restored person signs in, and sends it open', async () => {
    const { telemetry, sent, accesses } = rig();
    telemetry.record(beginAppOpened(telemetry.journeyEnv).event);
    telemetry.setOwner('user-1');
    await telemetry.flush();
    expect(sent.map((event) => event.type)).toEqual(['app_opened']);
    expect(accesses).toEqual(['open']);
  });

  it('keeps an open event across an offline spell and sends it when the connection returns', async () => {
    const { telemetry, sent, stored, time, failWith } = rig();
    failWith(new NetworkFailure('unreachable', 'offline'));
    telemetry.record(beginSigninSubmitted(telemetry.journeyEnv).event);
    await time.advanceBy(FLUSH_DELAY_MS);
    expect(stored()).toHaveLength(1);

    failWith(null);
    await time.advanceBy(SECOND_RETRY_MS);
    expect(sent).toHaveLength(1);
    expect(stored()).toEqual([]);
  });

  it('reports a client error as an operational event with the app version', async () => {
    const { telemetry, sent, time } = rig();
    telemetry.setOwner('user-1');
    telemetry.reportClientError(new Error('boom'), 'boundary');
    await time.advanceBy(FLUSH_DELAY_MS);

    expect(sent[0]).toMatchObject({
      type: 'client_error',
      payload: { source: 'boundary', message: 'boom', app_version: 'web-test' },
    });
  });

  it.each([
    ['first send', 0],
    ['retry', FLUSH_DELAY_MS + SAVE_DELAY_MS],
  ])('leaves no %s waiting after a sign-out or a dispose', async (_wait, afterMs) => {
    for (const end of ['signOut', 'dispose'] as const) {
      const { telemetry, time, failWith } = rig();
      time.setRandom(1);
      failWith(new NetworkFailure('unreachable', 'offline'));
      telemetry.recordScreenView('home');
      await time.advanceBy(afterMs);
      expect(time.pending()).toBeGreaterThan(0);

      telemetry[end]();

      expect(time.pending(), end).toBe(0);
    }
  });

  it('does nothing after it is disposed', async () => {
    const { telemetry, sent, time } = rig();
    telemetry.setOwner('user-1');
    telemetry.dispose();
    telemetry.recordScreenView('search');
    await time.advanceBy(FLUSH_DELAY_MS);
    expect(sent).toEqual([]);
  });
});
