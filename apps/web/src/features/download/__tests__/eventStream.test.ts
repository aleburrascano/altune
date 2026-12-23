import { createDownloadsService } from '@features/download';
import type { Connected } from '@features/download/__tests__/connectedDownloads';
import { connected, pass, phases } from '@features/download/__tests__/connectedDownloads';
import type { StreamOpening, StreamRequest } from '@features/download/ports/downloadPorts';
import { ApiError } from '@shared/failure';
import type { OpenStep } from '@testing/downloadFakes';
import { fakeAcquisition, fakeScheduler, sseText } from '@testing/downloadFakes';
import {
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  playlistRenamedFrameFactory,
  trackAddedToPlaylistFrameFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { recordingTelemetry } from '@testing/telemetryFakes';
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
const NOTICE_AFTER_MS = 3_000;
const FIRST_AND_SECOND = 2;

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

describe('keeping the stream of download events open', () => {
  describe('a stream that opens', () => {
    it('is live from its first bytes, not before, and hands over each frame', async () => {
      const harness = connected([], LIVE);
      const { service, wire, receive } = harness;
      await receive(acquisitionStartedFrameFactory.build());
      await ended(harness);
      await pass(harness, FIRST_WAIT_MS);
      await pass(harness, NOTICE_AFTER_MS);
      expect(wire.streams).toHaveLength(FIRST_AND_SECOND);
      expect(service.getState().interrupted).toBe(true);

      await receive(acquisitionProgressFrameFactory.build());

      expect(service.getState().interrupted).toBe(false);
      expect(phases(service)).toEqual({ 'track-1': 'downloading' });
      expect(wire.requests[0]?.lastEventId).toBe('');
    });
  });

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

    it('is tried again up to a quarter later, so that not every app comes back at once', async () => {
      const LATEST_FIRST_WAIT_MS = 1_250;
      const harness = connected([], LIVE);
      const { requests } = harness.wire;
      harness.chance.value = 1;
      await ended(harness);
      const sent = requests.length;

      await pass(harness, LATEST_FIRST_WAIT_MS - 1);
      expect(requests).toHaveLength(sent);
      await pass(harness, 1);

      expect(requests).toHaveLength(sent + 1);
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
      await pass(harness, FIRST_WAIT_MS - 1);
      expect(requests).toHaveLength(sent);
      await pass(harness, 1);

      expect(requests).toHaveLength(sent + 1);
    });

    it('names each attempt in the log, whether it was refused or lost', async () => {
      const refused: OpenStep = { kind: 'refused', status: HTTP_UNAVAILABLE };
      const harness = connected([], refused, LOST, LIVE);

      await ended(harness);
      await pass(harness, FIRST_WAIT_MS);
      await pass(harness, SECOND_WAIT_MS);

      expect(harness.warnings).toEqual([
        '[download] the event stream was refused (server); reconnecting (attempt 2)',
        '[download] the event stream failed; reconnecting (attempt 3)',
      ]);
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
      await pass(harness, SILENCE_MS - 1);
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
    it('may cut a frame in two chunks, which is read once the rest comes', async () => {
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
      const SECOND = { track_id: 'track-2', title: 'Second', artist: 'Ada Artist' };
      const { service, clock, wire, receive, stop } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'finding' });

      wire.streams[0]?.push(sseText(acquisitionStartedFrameFactory.build({ data: SECOND })));
      stop();
      await flushPromises();

      expect(service.getState().items).toEqual([]);
      expect(clock.pending()).toBe(0);
    });
  });

  describe('a refusal that comes after the person left', () => {
    it('is not logged', async () => {
      const opening = deferred<StreamOpening>();
      const warnings: string[] = [];
      const requests: StreamRequest[] = [];
      const service = createDownloadsService({
        opener: {
          open: (request) => {
            requests.push(request);
            return opening.promise;
          },
        },
        scheduler: fakeScheduler().scheduler,
        now: () => 0,
        acquisition: fakeAcquisition().port,
        telemetry: recordingTelemetry().telemetry,
        log: { warn: (message) => warnings.push(message) },
        random: () => 0,
        onLibraryFrame: () => false,
        onLibraryChanged: () => undefined,
      });
      const stop = service.connect();
      expect(requests).toHaveLength(1);

      stop();
      const error = new ApiError(HTTP_UNAVAILABLE, 'refused', undefined);
      opening.resolve({ kind: 'refused', error });
      await flushPromises();

      expect(warnings).toEqual([]);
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

    const FRAME_START =
      'id: evt-9\nevent: track_acquisition_started\ndata: {"track_id":"track-1","title":"';

    function frameOf(length: number): string {
      const end = '"}';
      return `${FRAME_START}${'y'.repeat(length - FRAME_START.length - end.length)}${end}\n\n`;
    }

    it.each([
      ['in one piece', []],
      ['cut before the limit', [LIMIT / HALVES]],
      ['cut just before its end', [LIMIT - 1]],
      ['cut between its two line ends', [LIMIT + 1]],
    ])('is measured the same however the text comes: %s', async (_how, cuts) => {
      async function rowsAfter(length: number): Promise<Record<string, string>> {
        const harness = connected();
        const text = frameOf(length);
        const ends = [...cuts, text.length];
        for (const [index, end] of ends.entries())
          await pushed(harness, text.slice(ends[index - 1] ?? 0, end));
        return phases(harness.service);
      }

      expect(await rowsAfter(LIMIT - 1)).toEqual({ 'track-1': 'finding' });
      expect(await rowsAfter(LIMIT)).toEqual({});
    });

    it('is named in the log by the id and the event that it began with', async () => {
      const harness = connected();

      await pushed(harness, START + HALF_THE_LIMIT + HALF_THE_LIMIT);

      expect(harness.about('longer than').map(({ details }) => details)).toEqual([
        [{ kind: 'tooLong', id: 'evt-9', event: 'x', limit: LIMIT }],
      ]);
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
      const { service, refreshes, receive, warnings } = connected();
      refreshes.fail = true;

      await receive(playlistRenamedFrameFactory.build(), acquisitionStartedFrameFactory.build());

      expect(warnings).toHaveLength(1);
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
    });

    it.each([
      [
        'its type, its id and its song',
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
});
