import type { ServerFrame } from '@features/download/core/frames';
import { startEventStream } from '@features/download/shell/eventStream';
import type { OpenStep } from '@testing/downloadFakes';
import { fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import {
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
} from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const ONE = 1;
const TWO = 2;
const THREE = 3;
const FOUR = 4;
const FIRST_DELAY_MS = 1_000;
const SECOND_DELAY_MS = 2_000;
const THIRD_DELAY_MS = 4_000;
const SILENCE_MS = 60_000;
const RETRY_AFTER_MS = 10_000;
const HTTP_UNAVAILABLE = 503;

interface Harness {
  readonly frames: ServerFrame[];
  readonly states: ('live' | 'down')[];
  readonly clock: ReturnType<typeof fakeScheduler>;
  readonly wire: ReturnType<typeof fakeOpener>;
  readonly stop: () => void;
  readonly onFrameFails: { fail: boolean };
  readonly warnings: string[];
  readonly lost: { readonly count: number };
}

function start(...steps: readonly OpenStep[]): Harness {
  const frames: ServerFrame[] = [];
  const states: ('live' | 'down')[] = [];
  const clock = fakeScheduler();
  const wire = fakeOpener(...steps);
  const onFrameFails = { fail: false };
  const warnings: string[] = [];
  const lost = { count: 0 };
  const stop = startEventStream({
    opener: wire.opener,
    scheduler: clock.scheduler,
    log: { warn: (message) => warnings.push(message) },
    random: () => 0,
    onFrame: (frame) => {
      if (onFrameFails.fail) throw new Error('handler broke');
      frames.push(frame);
    },
    onLive: () => states.push('live'),
    onDown: () => states.push('down'),
    onEventsLost: () => {
      lost.count += 1;
    },
  });
  return { frames, states, clock, wire, stop, onFrameFails, warnings, lost };
}

async function pushed(harness: Harness, index: number, text: string): Promise<void> {
  harness.wire.streams[index]?.push(text);
  await flushPromises();
}

describe('startEventStream', () => {
  it('connects, goes live on the first bytes and hands over each frame', async () => {
    const harness = start({ kind: 'live' });
    await flushPromises();
    expect(harness.states).toEqual([]);

    const frame = acquisitionStartedFrameFactory.build();
    await pushed(harness, 0, sseText(frame));

    expect(harness.states).toEqual(['live']);
    expect(harness.frames).toEqual([frame]);
    expect(harness.wire.requests[0]?.lastEventId).toBe('');
  });

  it('reconnects after the stream ends, asking again from the last event it saw', async () => {
    const harness = start({ kind: 'live' }, { kind: 'live' });
    const frame = acquisitionStartedFrameFactory.build({ id: 'evt-41' });
    await pushed(harness, 0, sseText(frame));

    harness.wire.streams[0]?.end();
    await flushPromises();
    expect(harness.states.at(-1)).toBe('down');
    expect(harness.wire.requests).toHaveLength(ONE);
    harness.clock.advance(FIRST_DELAY_MS);
    await flushPromises();

    expect(harness.wire.requests[1]?.lastEventId).toBe('evt-41');
    await pushed(harness, 1, sseText(acquisitionProgressFrameFactory.build({ id: 'evt-42' })));
    expect(harness.states.at(-1)).toBe('live');
    expect(harness.frames.map((seen) => seen.id)).toEqual(['evt-41', 'evt-42']);
  });

  it('backs off 1s, 2s, 4s while it cannot connect', async () => {
    const refused = { kind: 'throws', error: new Error('network down') } as const;
    const harness = start(refused, refused, refused, { kind: 'live' });
    await flushPromises();

    harness.clock.advance(FIRST_DELAY_MS - 1);
    await flushPromises();
    expect(harness.wire.requests).toHaveLength(ONE);
    harness.clock.advance(1);
    await flushPromises();
    expect(harness.wire.requests).toHaveLength(TWO);
    harness.clock.advance(SECOND_DELAY_MS - 1);
    await flushPromises();
    expect(harness.wire.requests).toHaveLength(TWO);
    harness.clock.advance(1);
    await flushPromises();
    expect(harness.wire.requests).toHaveLength(THREE);
    harness.clock.advance(THIRD_DELAY_MS - 1);
    await flushPromises();
    expect(harness.wire.requests).toHaveLength(THREE);
    harness.clock.advance(1);
    await flushPromises();

    expect(harness.wire.requests).toHaveLength(FOUR);
    expect(harness.states.at(-1)).toBe('down');
  });

  it('starts the backoff over once bytes arrive again', async () => {
    const harness = start({ kind: 'live' }, { kind: 'live' }, { kind: 'live' });
    await pushed(harness, 0, ': hello\n\n');
    harness.wire.streams[0]?.end();
    await flushPromises();
    harness.clock.advance(FIRST_DELAY_MS);
    await flushPromises();
    await pushed(harness, 1, ': hello\n\n');
    harness.wire.streams[1]?.end();
    await flushPromises();

    harness.clock.advance(FIRST_DELAY_MS);
    await flushPromises();

    expect(harness.wire.requests).toHaveLength(THREE);
  });

  it('waits at least as long as a refusal asks for', async () => {
    const harness = start(
      { kind: 'refused', status: HTTP_UNAVAILABLE, waitMs: RETRY_AFTER_MS },
      { kind: 'live' },
    );
    await flushPromises();

    harness.clock.advance(RETRY_AFTER_MS - 1);
    await flushPromises();
    expect(harness.wire.requests).toHaveLength(ONE);
    harness.clock.advance(1);
    await flushPromises();

    expect(harness.wire.requests).toHaveLength(TWO);
    expect(harness.states.at(-1)).toBe('down');
  });

  it('skips a frame with an unreadable payload and carries on', async () => {
    const harness = start({ kind: 'live' });
    const frame = acquisitionStartedFrameFactory.build();

    await pushed(harness, 0, `id: 1\nevent: x\ndata: {nope\n\n${sseText(frame)}`);

    expect(harness.frames).toEqual([frame]);
    expect(harness.states.at(-1)).toBe('live');
  });

  describe('a frame that never seems to end', () => {
    const LIMIT = 1_000_000;
    const START = 'id: evt-9\nevent: x\ndata: "';
    const HALF = 'y'.repeat(LIMIT / TWO);

    it('is dropped once a million characters are held, with one line in the log', async () => {
      const harness = start({ kind: 'live' });

      await pushed(harness, 0, START + HALF);
      expect(harness.lost.count).toBe(0);
      await pushed(harness, 0, HALF);
      await pushed(harness, 0, HALF + HALF);

      expect(harness.lost.count).toBe(ONE);
      expect(harness.warnings).toEqual([
        '[download] dropped a frame longer than 1000000 characters',
      ]);
    });

    it('takes no part of itself into the next frame, which is read', async () => {
      const harness = start({ kind: 'live' });
      const frame = acquisitionStartedFrameFactory.build();
      await pushed(harness, 0, START + HALF + HALF);

      await pushed(harness, 0, `id: evt-10\n\n${sseText(frame)}`);

      expect(harness.frames).toEqual([frame]);
      expect(harness.lost.count).toBe(ONE);
    });

    it('is read when it stays under that length', async () => {
      const harness = start({ kind: 'live' });

      await pushed(harness, 0, `event: x\ndata: {"a":"${HALF}`);
      await pushed(harness, 0, `"}\n\n`);

      expect(harness.frames).toHaveLength(ONE);
      expect(harness.lost.count).toBe(0);
    });
  });

  it('keeps reading when the handler throws on a frame', async () => {
    const harness = start({ kind: 'live' });
    harness.onFrameFails.fail = true;
    await pushed(harness, 0, sseText(acquisitionStartedFrameFactory.build({ id: 'a' })));
    harness.onFrameFails.fail = false;

    await pushed(harness, 0, sseText(acquisitionStartedFrameFactory.build({ id: 'b' })));

    expect(harness.frames.map((seen) => seen.id)).toEqual(['b']);
  });

  it.each([
    [
      'the id and the song',
      acquisitionStartedFrameFactory.build({ id: 'evt-7' }),
      '[download] handling the track_acquisition_started frame evt-7 of track track-1 failed',
    ],
    [
      'what it has, when the frame has no id and no song',
      { event: 'resync', data: {} },
      '[download] handling the resync frame failed',
    ],
  ])('names in the log %s of a frame that could not be handled', async (_what, frame, words) => {
    const harness = start({ kind: 'live' });
    harness.onFrameFails.fail = true;

    await pushed(harness, 0, sseText(frame));

    expect(harness.warnings).toEqual([words]);
  });

  it('says in the log which connection attempt went quiet', async () => {
    const harness = start({ kind: 'live' }, { kind: 'live' });
    await flushPromises();

    harness.clock.advance(SILENCE_MS);

    expect(harness.warnings).toEqual([
      '[download] the event stream went quiet; reconnecting (attempt 1)',
    ]);
    harness.stop();
  });

  it('treats a minute of silence as a dead connection and reconnects', async () => {
    const harness = start({ kind: 'live' }, { kind: 'live' });
    await pushed(harness, 0, ': hello\n\n');

    harness.clock.advance(SILENCE_MS);
    await flushPromises();
    expect(harness.wire.requests[0]?.signal.aborted).toBe(true);
    expect(harness.states.at(-1)).toBe('down');
    harness.clock.advance(FIRST_DELAY_MS);
    await flushPromises();

    expect(harness.wire.requests).toHaveLength(TWO);
    expect(harness.wire.requests[1]?.signal.aborted).toBe(false);
  });

  it('reconnects when the server accepts the connection and never sends headers', async () => {
    const harness = start({ kind: 'hangs' }, { kind: 'live' });
    await flushPromises();

    harness.clock.advance(SILENCE_MS);
    await flushPromises();
    expect(harness.wire.requests[0]?.signal.aborted).toBe(true);
    expect(harness.states.at(-1)).toBe('down');
    harness.clock.advance(FIRST_DELAY_MS);
    await flushPromises();

    expect(harness.wire.requests).toHaveLength(TWO);
  });

  it('aborts the request and schedules nothing once stopped', async () => {
    const harness = start({ kind: 'live' });
    await pushed(harness, 0, ': hello\n\n');

    harness.stop();
    await flushPromises();
    expect(harness.clock.pending()).toBe(0);
    harness.clock.advance(SILENCE_MS + SILENCE_MS);
    await flushPromises();

    expect(harness.wire.requests[0]?.signal.aborted).toBe(true);
    expect(harness.wire.requests).toHaveLength(ONE);
  });

  it('does not deliver a frame it had not read yet when it was stopped', async () => {
    const harness = start({ kind: 'live' });
    await flushPromises();

    harness.wire.streams[0]?.push(sseText(acquisitionStartedFrameFactory.build()));
    harness.stop();
    await flushPromises();

    expect(harness.frames).toEqual([]);
    expect(harness.states).toEqual([]);
  });

  it('does not deliver a frame that arrives after it was stopped', async () => {
    const harness = start({ kind: 'live' });
    await flushPromises();
    harness.stop();

    await pushed(harness, 0, sseText(acquisitionStartedFrameFactory.build()));

    expect(harness.frames).toEqual([]);
  });
});
