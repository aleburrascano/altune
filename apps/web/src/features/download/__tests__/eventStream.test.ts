import type { Connected } from '@features/download/__tests__/connectedDownloads';
import { connected, pass, phases } from '@features/download/__tests__/connectedDownloads';
import type { ServerFrame } from '@features/download/core/frames';
import { startEventStream } from '@features/download/shell/eventStream';
import type { OpenStep } from '@testing/downloadFakes';
import { fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import {
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  playlistRenamedFrameFactory,
  trackAddedToPlaylistFrameFactory,
} from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const HEARTBEAT = ': hello\n\n';
const LIVE: OpenStep = { kind: 'live' };
const HANGS: OpenStep = { kind: 'hangs' };
const LOST: OpenStep = { kind: 'throws', error: new Error('network down') };
const HTTP_UNAVAILABLE = 503;
const FIRST_WAIT_MS = 1_000;
const SECOND_WAIT_MS = 2_000;
const THIRD_WAIT_MS = 4_000;
const SILENCE_MS = 60_000;

async function pushed({ wire }: Connected, text: string): Promise<void> {
  await flushPromises();
  wire.streams.at(-1)?.push(text);
  await flushPromises();
}

async function ended({ wire }: Connected): Promise<void> {
  await flushPromises();
  wire.streams.at(-1)?.end();
  await flushPromises();
}

function isAborted({ wire }: Connected, request: number): boolean | undefined {
  return wire.requests[request]?.signal.aborted;
}

describe('a stream that ends or cannot be opened', () => {
  it('is asked for again from the last event that came, and followed from there', async () => {
    const harness = connected([], LIVE);
    const { service, wire, receive } = harness;
    await receive(acquisitionStartedFrameFactory.build({ id: 'evt-41' }));

    await ended(harness);
    await pass(harness, FIRST_WAIT_MS);
    await receive(acquisitionProgressFrameFactory.build({ id: 'evt-42' }));

    expect(wire.requests.map((request) => request.lastEventId)).toEqual(['', 'evt-41']);
    expect(phases(service)).toEqual({ 'track-1': 'downloading' });
  });

  it('is tried again after 1 s, 2 s and 4 s, and not before', async () => {
    const harness = connected([], LOST, LOST, LIVE);
    const { requests } = harness.wire;
    await ended(harness);

    for (const wait of [FIRST_WAIT_MS, SECOND_WAIT_MS, THIRD_WAIT_MS]) {
      const sent = requests.length;
      await pass(harness, wait - 1);
      expect(requests).toHaveLength(sent);
      await pass(harness, 1);
      expect(requests).toHaveLength(sent + 1);
    }
  });

  it('is tried again after 1 s once bytes have come, however often it failed before', async () => {
    const harness = connected([], LOST, LIVE, LIVE);
    const { requests } = harness.wire;
    await ended(harness);
    await pass(harness, FIRST_WAIT_MS);
    await pass(harness, SECOND_WAIT_MS);
    await pushed(harness, HEARTBEAT);
    const sent = requests.length;

    await ended(harness);
    await pass(harness, FIRST_WAIT_MS);

    expect(requests).toHaveLength(sent + 1);
  });

  it('is left alone for as long as the server asks when it refuses', async () => {
    const asked = 10_000;
    const refused: OpenStep = { kind: 'refused', status: HTTP_UNAVAILABLE, waitMs: asked };
    const harness = connected([], refused, LIVE);
    const { requests } = harness.wire;
    await ended(harness);
    await pass(harness, FIRST_WAIT_MS);
    const sent = requests.length;

    await pass(harness, asked - 1);
    expect(requests).toHaveLength(sent);
    await pass(harness, 1);

    expect(requests).toHaveLength(sent + 1);
  });
});

describe('a stream that goes quiet', () => {
  it('is dropped after 60 s, counted from the last bytes', async () => {
    const harness = connected();
    await pushed(harness, HEARTBEAT);
    await pass(harness, SILENCE_MS - 1);
    await pushed(harness, HEARTBEAT);

    await pass(harness, SILENCE_MS - 1);
    expect(isAborted(harness, 0)).toBe(false);
    await pass(harness, 1);

    expect(isAborted(harness, 0)).toBe(true);
  });

  it('is replaced by a new connection that stays open', async () => {
    const harness = connected([], LIVE);
    await pushed(harness, HEARTBEAT);
    const sent = harness.wire.requests.length;

    await pass(harness, SILENCE_MS);
    await pass(harness, FIRST_WAIT_MS);

    expect(harness.wire.requests).toHaveLength(sent + 1);
    expect(isAborted(harness, 1)).toBe(false);
  });

  it('is dropped too when the server never answers the request', async () => {
    const harness = connected([], HANGS, LIVE);
    await ended(harness);
    await pass(harness, FIRST_WAIT_MS);

    await pass(harness, SILENCE_MS - 1);
    expect(isAborted(harness, 1)).toBe(false);
    await pass(harness, 1);

    expect(isAborted(harness, 1)).toBe(true);
  });

  it('is named in the log with the number of its attempt', async () => {
    const harness = connected([], HANGS);
    await ended(harness);
    await pass(harness, FIRST_WAIT_MS);

    await pass(harness, SILENCE_MS);

    expect(harness.warnings).toEqual([
      '[download] the event stream went quiet; reconnecting (attempt 2)',
    ]);
  });
});

describe('the text of the stream', () => {
  it('may cut a frame in two chunks', async () => {
    const harness = connected();
    const text = sseText(acquisitionStartedFrameFactory.build());
    const middle = text.indexOf('track_id');

    await pushed(harness, text.slice(0, middle));
    expect(phases(harness.service)).toEqual({});
    await pushed(harness, text.slice(middle));

    expect(phases(harness.service)).toEqual({ 'track-1': 'finding' });
  });

  it('may hold a frame that cannot be read, which is logged and does not stop the next one', async () => {
    const harness = connected();
    const frame = acquisitionStartedFrameFactory.build();

    await pushed(harness, `id: 1\nevent: x\ndata: {nope\n\n${sseText(frame)}`);

    expect(phases(harness.service)).toEqual({ 'track-1': 'finding' });
    expect(harness.warnings).toEqual([
      '[download] dropped a frame with an unreadable payload (x, 5 chars)',
    ]);
  });

  it('is not read any more once the person left, even when it had already come', async () => {
    const { service, wire, stop } = connected();
    await flushPromises();

    wire.streams[0]?.push(sseText(acquisitionStartedFrameFactory.build()));
    stop();
    await flushPromises();

    expect(service.getState().items).toEqual([]);
  });
});

describe('a frame that never seems to end', () => {
  const LIMIT = 1_000_000;
  const HALVES = 2;
  const HALF_THE_LIMIT = 'y'.repeat(LIMIT / HALVES);
  const START = 'id: evt-9\nevent: x\ndata: "';

  it('is dropped once a million characters are held, and counts once as lost events', async () => {
    const harness = connected();
    const { script, warnings, receive } = harness;
    await receive(acquisitionStartedFrameFactory.build());

    await pushed(harness, START + HALF_THE_LIMIT);
    expect(script.statusAsked).toEqual([]);
    await pushed(harness, HALF_THE_LIMIT);
    await pushed(harness, HALF_THE_LIMIT + HALF_THE_LIMIT);

    expect(script.statusAsked).toEqual(['track-1']);
    expect(warnings).toEqual(['[download] dropped a frame longer than 1000000 characters']);
  });

  it('takes no part of itself into the next frame, which is read', async () => {
    const harness = connected();
    const frame = acquisitionStartedFrameFactory.build();
    await pushed(harness, START + HALF_THE_LIMIT + HALF_THE_LIMIT);

    await pushed(harness, `id: evt-10\n\n${sseText(frame)}`);

    expect(phases(harness.service)).toEqual({ 'track-1': 'finding' });
    expect(harness.warnings).toHaveLength(1);
  });

  it('is read when it stays under that length', async () => {
    const harness = connected();
    const text = sseText(
      acquisitionStartedFrameFactory.build({
        data: { track_id: 'track-1', title: HALF_THE_LIMIT, artist: 'Ada Artist' },
      }),
    );
    const middle = text.length / HALVES;

    await pushed(harness, text.slice(0, middle));
    await pushed(harness, text.slice(middle));

    expect(phases(harness.service)).toEqual({ 'track-1': 'finding' });
    expect(harness.warnings).toEqual([]);
  });
});

describe('a frame that breaks the app while it is handled', () => {
  it('does not stop the frames after it', async () => {
    const { service, refreshes, receive } = connected();
    refreshes.fail = true;

    await receive(playlistRenamedFrameFactory.build(), acquisitionStartedFrameFactory.build());

    expect(phases(service)).toEqual({ 'track-1': 'finding' });
  });

  it.each([
    [
      'its id and its song',
      trackAddedToPlaylistFrameFactory.build({ id: 'evt-7' }),
      '[download] handling the track_added_to_playlist frame evt-7 of track track-3 failed',
    ],
    [
      'only its type when it has no id and no song',
      playlistRenamedFrameFactory.build({ id: '' }),
      '[download] handling the playlist_renamed frame failed',
    ],
  ])('is named in the log by %s', async (_what, frame, words) => {
    const { refreshes, warnings, receive } = connected();
    refreshes.fail = true;

    await receive(frame);

    expect(warnings).toEqual([words]);
  });
});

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

async function pushedAt(harness: Harness, index: number, text: string): Promise<void> {
  harness.wire.streams[index]?.push(text);
  await flushPromises();
}

describe('startEventStream', () => {
  it('connects, goes live on the first bytes and hands over each frame', async () => {
    const harness = start({ kind: 'live' });
    await flushPromises();
    expect(harness.states).toEqual([]);

    const frame = acquisitionStartedFrameFactory.build();
    await pushedAt(harness, 0, sseText(frame));

    expect(harness.states).toEqual(['live']);
    expect(harness.frames).toEqual([frame]);
    expect(harness.wire.requests[0]?.lastEventId).toBe('');
  });

  it('aborts the request and schedules nothing once stopped', async () => {
    const harness = start({ kind: 'live' });
    await pushedAt(harness, 0, ': hello\n\n');

    harness.stop();
    await flushPromises();
    expect(harness.clock.pending()).toBe(0);
    harness.clock.advance(SILENCE_MS + SILENCE_MS);
    await flushPromises();

    expect(harness.wire.requests[0]?.signal.aborted).toBe(true);
    expect(harness.wire.requests).toHaveLength(1);
  });

  it('does not deliver a frame that arrives after it was stopped', async () => {
    const harness = start({ kind: 'live' });
    await flushPromises();
    harness.stop();

    await pushedAt(harness, 0, sseText(acquisitionStartedFrameFactory.build()));

    expect(harness.frames).toEqual([]);
  });
});
