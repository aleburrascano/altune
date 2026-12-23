import type { Connected } from '@features/download/__tests__/connectedDownloads';
import {
  connected,
  PENDING_REPORT,
  phases,
  READY_REPORT,
  reasons,
} from '@features/download/__tests__/connectedDownloads';
import type { RetryOutcome } from '@features/download/core/retry';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import { ApiError } from '@shared/failure';
import { beginRetryTapped, holdSaveRequested, holdStarted } from '@shared/telemetry';
import type { OpenStep, RetryAnswer } from '@testing/downloadFakes';
import { MISSING_TRACK, sseText } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  playlistRenamedFrameFactory,
  resyncFrameFactory,
  trackDeletedFrameFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FAILED_HOLD_MS = 4_000;
const REFRESH_MS = 300;
const POLL_DOWN_MS = 10_000;
const SECOND_MS = 1_000;
const RETRY_REPLY_MS = 15_000;
const ONE_CALL = 1;
const SERVER_ERROR = 500;
const NO_CALLS = 0;
const FIRST_AND_SECOND = 2;
const LOST: OpenStep = { kind: 'throws', error: new Error('network down') };
const BACK_AFTER_MS = 15_000;

describe('following the downloads of the person who is signed in', () => {
  describe('a song moves along as its events come', () => {
    it('follows a track from start to progress to completion and then lets it go', async () => {
      const { service, clock, receive } = connected();

      await receive(acquisitionStartedFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      await receive(acquisitionProgressFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'downloading' });
      await receive(acquisitionCompletedFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      clock.advance(DWELL_MS);
      expect(phases(service)).toEqual({ 'track-1': 'done' });
      clock.advance(DONE_HOLD_MS);

      expect(phases(service)).toEqual({});
    });

    it('drops a late start and a late progress for a track that already finished', async () => {
      const { service, receive } = connected();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
        acquisitionProgressFrameFactory.build(),
        acquisitionStartedFrameFactory.build({ id: 'evt-replayed' }),
      );

      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
    });

    it('still shows a finished song as done when a late progress came after its end', async () => {
      const { service, clock, receive } = connected();
      const { data, ...head } = acquisitionProgressFrameFactory.build();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
        { ...head, data: { ...data, stage: 'store' } },
      );

      clock.advance(DWELL_MS);

      expect(phases(service)).toEqual({ 'track-1': 'done' });
    });

    it('lists no row when a reconnect repeats the completion a poll already showed', async () => {
      const { service, clock, wire, script, receive } = connected([], { kind: 'live' });
      script.reports.push({ status: 'ready', facts: null });
      await receive(acquisitionStartedFrameFactory.build());
      wire.streams[0]?.fail(new Error('stream broke'));
      await flushPromises();
      clock.advance(POLL_DOWN_MS);
      await flushPromises();
      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      clock.advance(DWELL_MS + DONE_HOLD_MS);
      expect(phases(service)).toEqual({});

      wire.streams[1]?.push(sseText(acquisitionCompletedFrameFactory.build()));
      await flushPromises();

      expect(wire.streams).toHaveLength(FIRST_AND_SECOND);
      expect(phases(service)).toEqual({});
    });

    it('keeps no reason for a repeated failure of a song that has left the list', async () => {
      const { service, clock, receive } = connected();
      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
      clock.advance(FAILED_HOLD_MS);

      await receive(acquisitionFailedFrameFactory.build({ id: 'evt-again' }));

      expect(reasons(service)).toEqual({});
    });

    it('leaves no timer behind when a failed song is deleted', async () => {
      const { service, clock, receive } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      clock.advance(REFRESH_MS);
      const timersBefore = clock.pending();
      await receive(acquisitionFailedFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'failed' });
      expect(clock.pending()).toBeGreaterThan(timersBefore);

      await receive(trackDeletedFrameFactory.build());
      clock.advance(REFRESH_MS);

      expect(phases(service)).toEqual({});
      expect(clock.pending()).toBe(timersBefore);
    });

    it('waits the whole dwell again after a repeated completion', async () => {
      const { service, clock, receive } = connected();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );
      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      clock.advance(DWELL_MS - 1);

      await receive(acquisitionCompletedFrameFactory.build({ id: 'evt-again' }));
      clock.advance(DWELL_MS - 1);
      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      clock.advance(1);

      expect(phases(service)).toEqual({ 'track-1': 'done' });
    });

    it('tells a listener of each change until it leaves', async () => {
      const { service, receive } = connected();
      const heard: string[] = [];
      const leave = service.subscribe(() => heard.push('change'));
      await receive(acquisitionStartedFrameFactory.build());
      const heardOfTheStart = heard.length;
      expect(heardOfTheStart).toBeGreaterThan(NO_CALLS);
      await receive(acquisitionProgressFrameFactory.build());
      const heardBefore = heard.length;
      expect(heardBefore).toBeGreaterThan(heardOfTheStart);

      leave();
      await receive(acquisitionCompletedFrameFactory.build());

      expect(heard).toHaveLength(heardBefore);
    });

    it('keeps its rows on a frame type and on a progress stage it does not know', async () => {
      const { service, receive } = connected();
      const progress = acquisitionProgressFrameFactory.build();
      await receive(
        acquisitionStartedFrameFactory.build(),
        { ...progress, event: 'track_teleported' },
        { ...progress, data: { ...progress.data, stage: 'transcode' } },
      );

      expect(phases(service)).toEqual({ 'track-1': 'finding' });
    });

    it('says in the log which frame type it did not know', async () => {
      const { receive, warnings } = connected();

      await receive({ ...acquisitionStartedFrameFactory.build(), event: 'track_teleported' });

      expect(warnings).toEqual(['[download] ignored an unknown track_teleported frame']);
    });
  });

  describe('the library is refreshed when a frame changes it', () => {
    it('asks for one refresh for a burst of events', async () => {
      const { clock, refreshes, receive } = connected();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
        resyncFrameFactory.build(),
      );
      expect(refreshes.count).toBe(NO_CALLS);

      clock.advance(REFRESH_MS);

      expect(refreshes.count).toBe(ONE_CALL);
    });

    it('refreshes 300 ms after the first frame of a burst, not after the last', async () => {
      const { clock, refreshes, receive } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      clock.advance(REFRESH_MS - 1);
      await receive(acquisitionCompletedFrameFactory.build());
      expect(refreshes.count).toBe(NO_CALLS);

      clock.advance(1);

      expect(refreshes.count).toBe(ONE_CALL);
    });

    it('refreshes again for a frame after the burst', async () => {
      const { clock, refreshes, receive } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      clock.advance(REFRESH_MS);

      await receive(acquisitionCompletedFrameFactory.build());
      clock.advance(REFRESH_MS);

      expect(refreshes.count).toBe(ONE_CALL + ONE_CALL);
    });

    it('hands a playlist frame to the library and skips the refresh when the library claims it', async () => {
      const { clock, refreshes, receive } = connected();
      refreshes.claim.add('playlist_renamed');

      await receive(playlistRenamedFrameFactory.build());
      clock.advance(REFRESH_MS);

      expect(refreshes.frames).toEqual(['playlist_renamed']);
      expect(refreshes.count).toBe(NO_CALLS);
    });

    it('hands the library no frame that is about a download', async () => {
      const { service, refreshes, receive } = connected();

      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionProgressFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );

      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      expect(refreshes.frames).toEqual([]);
    });

    it('still refreshes the library for a playlist frame the library does not claim', async () => {
      const { clock, refreshes, receive } = connected();

      await receive(playlistRenamedFrameFactory.build());
      clock.advance(REFRESH_MS);

      expect(refreshes.count).toBe(ONE_CALL);
    });

    it('does not refresh for progress alone', async () => {
      const { service, clock, refreshes, receive } = connected();
      await receive(acquisitionProgressFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'downloading' });

      clock.advance(REFRESH_MS);

      expect(refreshes.count).toBe(NO_CALLS);
    });

    it('keeps following events when the refresh of the library breaks', async () => {
      const { service, clock, refreshes, receive, warnings } = connected();
      refreshes.fail = true;
      await receive(acquisitionStartedFrameFactory.build());
      clock.advance(REFRESH_MS);
      expect(warnings).toEqual(['[download] refreshing the library failed']);

      await receive(acquisitionProgressFrameFactory.build());

      expect(phases(service)).toEqual({ 'track-1': 'downloading' });
    });
  });

  describe('signing out ends everything', () => {
    it('aborts the stream, clears every entry and leaves no timer behind', async () => {
      const { service, clock, wire, stop, receive } = connected();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );

      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      expect(clock.pending()).toBeGreaterThan(NO_CALLS);
      stop();
      await flushPromises();

      expect(wire.requests[0]?.signal.aborted).toBe(true);
      expect(service.getState()).toEqual({ items: [], interrupted: false, now: 0 });
      expect(clock.pending()).toBe(NO_CALLS);
    });

    it('changes nothing when the answer to a retry arrives after sign-out', async () => {
      const answer = deferred<RetryOutcome>();
      const { service, clock, refreshes, recorded, stop, receive } = connected([answer.promise]);
      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
      const sent = service.retry('track-1');
      expect(phases(service)).toEqual({ 'track-1': 'retrying' });
      stop();
      const recordedBefore = recorded.events.length;

      answer.resolve({ kind: 'started' });
      await sent;
      clock.advance(REFRESH_MS);

      expect(service.getState().items).toEqual([]);
      expect(refreshes.count).toBe(NO_CALLS);
      expect(recorded.events).toHaveLength(recordedBefore);
    });

    it('logs nothing when a retry breaks after sign-out, and its caller still gets an answer', async () => {
      const reply = deferred<Error>();
      const { service, receive, stop, warnings } = connected([
        reply.promise.then((error) => Promise.reject(error)),
      ]);
      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
      const sent = service.retry('track-1');
      expect(phases(service)).toEqual({ 'track-1': 'retrying' });

      stop();
      reply.resolve(new Error('the session is gone'));

      expect(await sent).toEqual({ kind: 'refused', refusal: 'unknown' });
      expect(warnings).toEqual([]);
    });

    it('records nothing when the status of a finished track arrives after sign-out', async () => {
      const answer = deferred<TrackStatusReport>();
      const { script, recorded, stop, receive } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push(answer.promise);
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );
      expect(script.statusAsked).toEqual(['track-1']);
      stop();
      const recordedBefore = recorded.events.length;

      answer.resolve(READY_REPORT);
      await flushPromises();

      expect(recorded.events).toHaveLength(recordedBefore);
    });

    it('records nothing when the status of a finished track cannot be read after sign-out', async () => {
      const answer = deferred<Error>();
      const { script, recorded, stop, receive } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push(answer.promise.then((error) => Promise.reject(error)));
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );
      expect(script.statusAsked).toEqual(['track-1']);
      stop();
      const recordedBefore = recorded.events.length;

      answer.resolve(new Error('signed out'));
      await flushPromises();

      expect(recorded.events).toHaveLength(recordedBefore);
    });

    it('refreshes no library after sign-out for a frame that came before it', async () => {
      const { service, clock, refreshes, stop, receive } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'finding' });

      stop();
      clock.advance(REFRESH_MS);

      expect(refreshes.count).toBe(NO_CALLS);
    });

    it('changes nothing when the answer to a poll arrives after sign-out', async () => {
      const answer = deferred<TrackStatusReport>();
      const { service, clock, wire, script, refreshes, recorded, stop, receive } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      clock.advance(REFRESH_MS);
      script.reports.push(answer.promise);
      wire.streams[0]?.end();
      await flushPromises();
      clock.advance(POLL_DOWN_MS);
      stop();
      const recordedBefore = recorded.events.length;

      answer.resolve(READY_REPORT);
      await flushPromises();
      clock.advance(REFRESH_MS);

      expect(script.statusAsked).toEqual(['track-1']);
      expect(service.getState().items).toEqual([]);
      expect(refreshes.count).toBe(ONE_CALL);
      expect(recorded.events).toHaveLength(recordedBefore);
    });

    it('follows the stream from no earlier event and refreshes the library for the next account', async () => {
      const { service, clock, wire, refreshes, stop, receive } = connected([], { kind: 'live' });
      await receive(acquisitionStartedFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      stop();

      service.connect();
      await flushPromises();
      expect(wire.requests.map((request) => request.lastEventId)).toEqual(['', '']);
      wire.streams[1]?.push(sseText(acquisitionStartedFrameFactory.build()));
      await flushPromises();
      clock.advance(REFRESH_MS);

      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      expect(refreshes.count).toBe(ONE_CALL);
    });

    it('asks nothing for the next account about a check the old one waited for', async () => {
      const answer = deferred<TrackStatusReport>();
      const { service, clock, script, stop, receive } = connected([], { kind: 'live' });
      script.reports.push(answer.promise);
      await receive(acquisitionStartedFrameFactory.build(), resyncFrameFactory.build());
      await receive(resyncFrameFactory.build());
      stop();
      service.connect();
      await receive(acquisitionStartedFrameFactory.build());

      answer.resolve(PENDING_REPORT);
      await flushPromises();
      clock.advance(POLL_DOWN_MS);
      await flushPromises();

      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      expect(script.statusAsked).toEqual(['track-1']);
    });

    it('sends the next account one retry of its own while the old one waits, and no second when the old one ends', async () => {
      const [old, next] = [deferred<RetryOutcome>(), deferred<RetryOutcome>()];
      const { service, script, stop, receive } = connected([old.promise, next.promise], {
        kind: 'live',
      });
      const failure = [
        acquisitionStartedFrameFactory.build(),
        acquisitionFailedFrameFactory.build(),
      ];
      await receive(...failure);
      const oldRetry = service.retry('track-1');
      stop();
      service.connect();
      await receive(...failure);

      const running = service.retry('track-1');
      old.resolve({ kind: 'refused', refusal: 'signed-out' });
      await oldRetry;
      const again = service.retry('track-1');
      next.resolve({ kind: 'started' });

      expect(await Promise.all([running, again])).toEqual([
        { kind: 'started' },
        { kind: 'started' },
      ]);
      expect(script.asked).toEqual(['track-1', 'track-1']);
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
    });
  });

  describe('running songs are asked about while the stream is down', () => {
    async function cutOff(steps: readonly OpenStep[] = []) {
      const harness = connected([], ...steps);
      await harness.receive(acquisitionStartedFrameFactory.build());
      harness.wire.streams[0]?.end();
      await flushPromises();
      async function pass(ms: number): Promise<void> {
        for (let passed = 0; passed < ms; passed += SECOND_MS) {
          harness.clock.advance(SECOND_MS);
          await flushPromises();
        }
      }
      return { ...harness, pass };
    }

    it('asks for the status 10 s after it went down and then every 10 s, however many reconnects fail', async () => {
      const { script, wire, pass } = await cutOff();

      await pass(POLL_DOWN_MS - SECOND_MS);
      expect(script.statusAsked).toEqual([]);
      await pass(SECOND_MS);
      expect(script.statusAsked).toEqual(['track-1']);
      await pass(POLL_DOWN_MS - SECOND_MS);
      expect(script.statusAsked).toEqual(['track-1']);
      await pass(SECOND_MS);

      expect(script.statusAsked).toEqual(['track-1', 'track-1']);
      expect(wire.requests.length).toBeGreaterThan(1);
    });

    it.each([
      ['the reason the server gives', 'storage_failed'],
      ['an unknown reason when the answer says so', 'unknown'],
    ] as const)('fails a track the server says has failed, with %s', async (_what, reason) => {
      const { service, script, pass } = await cutOff();
      script.reports.push({ status: 'failed', reason, facts: null });

      await pass(POLL_DOWN_MS);

      expect(phases(service)).toEqual({ 'track-1': 'failed' });
      expect(reasons(service)).toEqual({ 'track-1': reason });
    });

    it('finishes a track the server says is ready, and refreshes the library', async () => {
      const { service, clock, script, refreshes, pass } = await cutOff();
      clock.advance(REFRESH_MS);
      script.reports.push(READY_REPORT);

      await pass(POLL_DOWN_MS);
      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      await pass(SECOND_MS);

      expect(refreshes.count).toBe(ONE_CALL + ONE_CALL);
    });

    it.each<[string, TrackStatusReport | Error]>([
      ['still pending', PENDING_REPORT],
      ['a status it does not know', { status: 'unknown' }],
      ['no answer', new Error('status down')],
    ])('leaves a track as it is on %s, and asks again', async (_what, answer) => {
      const { service, clock, script, refreshes, pass } = await cutOff();
      clock.advance(REFRESH_MS);
      script.reports.push(answer);

      await pass(POLL_DOWN_MS);
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      await pass(POLL_DOWN_MS);

      expect(script.statusAsked).toEqual(['track-1', 'track-1']);
      expect(refreshes.count).toBe(ONE_CALL);
    });

    it('leaves no timer behind when the person signs out meanwhile', async () => {
      const { clock, stop, script, pass } = await cutOff();
      await pass(POLL_DOWN_MS);
      expect(script.statusAsked).toEqual(['track-1']);

      stop();

      expect(clock.pending()).toBe(NO_CALLS);
    });

    it('leaves no timer behind when the person signs out before the notice shows', async () => {
      const { service, clock, wire, stop, pass } = await cutOff();
      await pass(SECOND_MS);
      expect(wire.requests).toHaveLength(FIRST_AND_SECOND);
      expect(service.getState().interrupted).toBe(false);
      expect(clock.pending()).toBeGreaterThan(NO_CALLS);

      stop();

      expect(clock.pending()).toBe(NO_CALLS);
    });

    it('stops asking once the stream is live again', async () => {
      const { script, receive, pass } = await cutOff([LOST, LOST, LOST, { kind: 'live' }]);
      await pass(POLL_DOWN_MS);
      expect(script.statusAsked).toEqual(['track-1']);
      await pass(BACK_AFTER_MS - POLL_DOWN_MS);
      await receive(acquisitionProgressFrameFactory.build());

      await pass(POLL_DOWN_MS + POLL_DOWN_MS);

      expect(script.statusAsked).toEqual(['track-1']);
    });

    it('starts a new 10 s wait when it goes down again', async () => {
      const { script, wire, receive, pass } = await cutOff([{ kind: 'live' }]);
      await pass(SECOND_MS);
      await receive(acquisitionProgressFrameFactory.build());
      await pass(POLL_DOWN_MS);
      wire.streams.at(-1)?.end();
      await flushPromises();

      await pass(POLL_DOWN_MS - SECOND_MS);
      expect(script.statusAsked).toEqual([]);
      await pass(SECOND_MS);

      expect(script.statusAsked).toEqual(['track-1']);
    });

    it('lets a track go that the server no longer knows, as a live delete does, and logs no failure', async () => {
      const { service, clock, script, refreshes, warnings, pass } = await cutOff();
      clock.advance(REFRESH_MS);
      script.reports.push(MISSING_TRACK);

      await pass(POLL_DOWN_MS);
      await pass(POLL_DOWN_MS);

      expect(service.getState().items).toEqual([]);
      expect(script.statusAsked).toEqual(['track-1']);
      expect(refreshes.count).toBe(ONE_CALL + ONE_CALL);
      expect(warnings.filter((warning) => warning.includes('status'))).toEqual([]);
    });

    it('does not ask again for a track whose last status request still waits', async () => {
      const answer = deferred<TrackStatusReport>();
      const { script, pass } = await cutOff();
      script.reports.push(answer.promise);

      await pass(POLL_DOWN_MS + POLL_DOWN_MS);
      expect(script.statusAsked).toEqual(['track-1']);
      answer.resolve(PENDING_REPORT);
      await pass(POLL_DOWN_MS);

      expect(script.statusAsked).toEqual(['track-1', 'track-1']);
    });
  });

  describe('a late status answer changes nothing that moved on', () => {
    async function askedThenBackLive(outcomes: readonly RetryAnswer[] = []) {
      const answer = deferred<TrackStatusReport>();
      const harness = connected(outcomes, LOST, LOST, LOST, { kind: 'live' });
      await harness.receive(acquisitionStartedFrameFactory.build());
      harness.script.reports.push(answer.promise);
      harness.wire.streams[0]?.end();
      await flushPromises();
      for (let passed = 0; passed < BACK_AFTER_MS; passed += SECOND_MS) {
        harness.clock.advance(SECOND_MS);
        await flushPromises();
      }
      expect(harness.script.statusAsked).toEqual(['track-1']);
      expect(harness.wire.streams).toHaveLength(FIRST_AND_SECOND);
      return { ...harness, answer };
    }

    it('does not list a track again that finished live and left', async () => {
      const { service, clock, receive, answer } = await askedThenBackLive();
      await receive(acquisitionCompletedFrameFactory.build());
      clock.advance(DWELL_MS);
      clock.advance(DONE_HOLD_MS);

      answer.resolve(READY_REPORT);
      await flushPromises();

      expect(phases(service)).toEqual({});
    });

    it('does not fail the retry of a track that was asked about before it', async () => {
      const { service, receive, answer } = await askedThenBackLive([{ kind: 'started' }]);
      await receive(acquisitionFailedFrameFactory.build());
      await service.retry('track-1');

      answer.resolve({ status: 'failed', reason: 'download_failed', facts: null });
      await flushPromises();

      expect(phases(service)).toEqual({ 'track-1': 'finding' });
    });

    it('asks again after a resync when the older answer may come from before the gap', async () => {
      const { service, script, receive, answer } = await askedThenBackLive();
      script.reports.push(READY_REPORT);
      await receive(resyncFrameFactory.build());
      expect(script.statusAsked).toEqual(['track-1']);

      answer.resolve(PENDING_REPORT);
      await flushPromises();

      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
    });
  });

  describe('a gap the server cannot replay is closed by asking', () => {
    it('settles every running track from its status, leaves the settled ones, and refreshes the library', async () => {
      const { service, clock, script, refreshes, receive } = connected();
      const second = { track_id: 'track-2', title: 'Second', artist: 'Ada Artist' };
      const third = { track_id: 'track-3', title: 'Third', artist: 'Ada Artist' };
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionStartedFrameFactory.build({ id: 'evt-8', data: second }),
        acquisitionStartedFrameFactory.build({ id: 'evt-9', data: third }),
        acquisitionFailedFrameFactory.build(),
      );
      clock.advance(REFRESH_MS);
      script.statusAsked.length = 0;
      script.reports.push(READY_REPORT, PENDING_REPORT);

      await receive(resyncFrameFactory.build());
      clock.advance(REFRESH_MS);

      expect(script.statusAsked.slice(0, FIRST_AND_SECOND)).toEqual(['track-2', 'track-3']);
      expect(phases(service)).toEqual({
        'track-1': 'failed',
        'track-2': 'finishing',
        'track-3': 'finding',
      });
      expect(refreshes.count).toBe(ONE_CALL + ONE_CALL);
    });
  });

  describe('a failed song can be retried', () => {
    const failedTrack = acquisitionFailedFrameFactory.build();

    it('restarts a failed entry when the server accepts the retry, drops its reason and refreshes the library', async () => {
      const { service, clock, refreshes, script, receive } = connected([{ kind: 'started' }]);
      await receive(acquisitionStartedFrameFactory.build(), failedTrack);
      clock.advance(REFRESH_MS);
      expect(reasons(service)).toEqual({ 'track-1': 'no_match_found' });

      const outcome = await service.retry('track-1');

      expect(outcome).toEqual({ kind: 'started' });
      expect(script.asked).toEqual(['track-1']);
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      expect(reasons(service)).toEqual({});
      clock.advance(REFRESH_MS);
      expect(refreshes.count).toBe(ONE_CALL + ONE_CALL);
    });

    it('keeps the failed entry for another hold when the server refuses', async () => {
      const { service, clock, receive } = connected([{ kind: 'refused', refusal: 'cooling-down' }]);
      await receive(acquisitionStartedFrameFactory.build(), failedTrack);
      clock.advance(FAILED_HOLD_MS - DWELL_MS);

      const outcome = await service.retry('track-1');
      clock.advance(DWELL_MS + DWELL_MS);

      expect(outcome).toEqual({ kind: 'refused', refusal: 'cooling-down' });
      expect(phases(service)).toEqual({ 'track-1': 'failed' });
      clock.advance(FAILED_HOLD_MS);
      expect(phases(service)).toEqual({});
    });

    it.each([
      ['failure', failedTrack, 'failed'],
      ['completion', acquisitionCompletedFrameFactory.build(), 'finishing'],
    ])(
      'keeps the row where a live %s put it when the accepted reply comes after',
      async (_name, live, phase) => {
        const reply = deferred<RetryOutcome>();
        const { service, receive } = connected([reply.promise]);
        await receive(acquisitionStartedFrameFactory.build(), failedTrack);

        const outcome = service.retry('track-1');
        expect(phases(service)).toEqual({ 'track-1': 'retrying' });
        await receive(live);
        reply.resolve({ kind: 'started' });

        expect(await outcome).toEqual({ kind: 'started' });
        expect(phases(service)).toEqual({ 'track-1': phase });
      },
    );

    it('keeps the row while its retry waits, then for one more hold after a late refusal', async () => {
      const reply = deferred<RetryOutcome>();
      const { service, clock, receive } = connected([reply.promise]);
      await receive(acquisitionStartedFrameFactory.build(), failedTrack);
      clock.advance(FAILED_HOLD_MS - 1);

      const outcome = service.retry('track-1');
      clock.advance(RETRY_REPLY_MS);
      reply.resolve({ kind: 'refused', refusal: 'timeout' });
      await outcome;

      expect(phases(service)).toEqual({ 'track-1': 'failed' });
      clock.advance(FAILED_HOLD_MS - 1);
      expect(phases(service)).toEqual({ 'track-1': 'failed' });
      clock.advance(1);
      expect(phases(service)).toEqual({});
    });

    it('sends one request when asked twice for the same track at once', async () => {
      const { service, script, receive } = connected([{ kind: 'started' }]);
      await receive(acquisitionStartedFrameFactory.build(), failedTrack);

      const results = await Promise.all([service.retry('track-1'), service.retry('track-1')]);

      expect(script.asked).toEqual(['track-1']);
      expect(results).toEqual([{ kind: 'started' }, { kind: 'started' }]);
    });

    it('gives each of two waiting retries its own answer when the first is refused', async () => {
      const [first, second] = [deferred<RetryOutcome>(), deferred<RetryOutcome>()];
      const { service, receive } = connected([first.promise, second.promise]);
      await receive(
        failedTrack,
        acquisitionFailedFrameFactory.build({
          id: 'evt-2',
          data: { track_id: 'track-2', reason: 'no_match_found' },
        }),
      );

      const refused = service.retry('track-1');
      const accepted = service.retry('track-2');
      first.resolve({ kind: 'refused', refusal: 'server' });
      await refused;
      expect(phases(service)).toEqual({ 'track-1': 'failed', 'track-2': 'retrying' });
      second.resolve({ kind: 'started' });
      await accepted;

      expect(phases(service)).toEqual({ 'track-1': 'failed', 'track-2': 'finding' });
    });

    it('does not refresh the library when the server refuses', async () => {
      const { service, clock, refreshes, receive } = connected([
        { kind: 'refused', refusal: 'cooling-down' },
      ]);
      await receive(acquisitionStartedFrameFactory.build(), failedTrack);
      clock.advance(REFRESH_MS);
      expect(refreshes.count).toBe(ONE_CALL);

      const { kind } = await service.retry('track-1');
      expect(kind).toBe('refused');
      clock.advance(REFRESH_MS);

      expect(refreshes.count).toBe(ONE_CALL);
    });

    it('can retry again after a refusal', async () => {
      const { service, script, receive } = connected([
        { kind: 'refused', refusal: 'rate-limited' },
        { kind: 'started' },
      ]);
      await receive(acquisitionStartedFrameFactory.build(), failedTrack);

      await service.retry('track-1');
      const second = await service.retry('track-1');

      expect(second).toEqual({ kind: 'started' });
      expect(script.asked).toEqual(['track-1', 'track-1']);
    });
  });

  interface Typed {
    readonly type: string;
  }

  function typesOf(events: readonly Typed[]): string[] {
    return events.map((event) => event.type);
  }

  describe('each step of a download is reported as usage', () => {
    it.each([
      ['start', []],
      ['completion', [acquisitionCompletedFrameFactory.build()]],
      ['failure', [acquisitionFailedFrameFactory.build()]],
    ])('says that what it shows after a %s matches the server', async (_name, more) => {
      const { receive, recorded } = connected();

      await receive(acquisitionStartedFrameFactory.build(), ...more);

      const shown = recorded.events.filter((event) => event.type === 'status_shown');
      expect(shown).toHaveLength(more.length + 1);
      expect(shown.at(-1)).toMatchObject({ payload: { shown_matches_server: true } });
    });

    it('sends acquire_finished as failed with the reason in the words of the event, and no track_playable', async () => {
      const { receive, script, recorded } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push({ status: 'failed', reason: 'no_match_found', facts: null });

      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());

      expect(typesOf(recorded.events)).not.toContain('track_playable');
      expect(recorded.events.find((event) => event.type === 'acquire_finished')).toMatchObject({
        payload: { failed: true, playable: false, failure_reason: 'no_source' },
      });
    });

    function sourcesOf(recorded: Connected['recorded']): unknown[] {
      return recorded.events
        .filter((event) => event.type === 'server_state_changed')
        .map((event) => event.payload?.source);
    }

    it.each([
      ['a late start', acquisitionStartedFrameFactory.build({ id: 'evt-again' })],
      ['a repeated completion', acquisitionCompletedFrameFactory.build({ id: 'evt-again' })],
    ])('sends nothing and asks nothing for %s of a finished song', async (_what, again) => {
      const { clock, script, receive, recorded } = connected();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );
      clock.advance(DWELL_MS);
      clock.advance(DONE_HOLD_MS);
      const recordedBefore = typesOf(recorded.events);
      expect(script.statusAsked).toEqual(['track-1']);

      await receive(again);

      expect(typesOf(recorded.events)).toEqual(recordedBefore);
      expect(script.statusAsked).toEqual(['track-1']);
    });

    it('still reports and asks about a first completion of a song it had no row for', async () => {
      const { script, receive, recorded } = connected();

      await receive(acquisitionCompletedFrameFactory.build());

      expect(typesOf(recorded.events)).toEqual(['server_state_changed', 'status_shown']);
      expect(script.statusAsked).toEqual(['track-1']);
    });

    it('says that a live change came from the stream and a checked one from a poll', async () => {
      const { clock, wire, receive, script, recorded } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      expect(sourcesOf(recorded)).toEqual(['sse']);
      script.reports.push(READY_REPORT);
      wire.streams[0]?.end();
      await flushPromises();

      clock.advance(POLL_DOWN_MS);
      await flushPromises();

      expect(sourcesOf(recorded)).toEqual(['sse', 'poll']);
    });

    it('reports the name, the playable song and the finish once per save, with every server timing', async () => {
      const { receive, script, recorded } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push(READY_REPORT);

      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionProgressFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build({ id: 'evt-again' }),
      );

      const once = ['download_bar_shows_track_name', 'track_playable', 'acquire_finished'];
      const sent = recorded.events.filter((event) => once.includes(event.type));
      expect(typesOf(sent)).toEqual(once);
      expect(sent[1]).toMatchObject({
        payload: {
          queue_wait_ms: 11,
          search_ms: 12,
          select_ms: 13,
          download_ms: 14,
          verify_ms: 15,
          tag_ms: 16,
          store_ms: 17,
          update_track_ms: 18,
        },
      });
    });

    it('says how long the song waited in the queue when it reports the finish', async () => {
      const { receive, script, recorded } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push(READY_REPORT);

      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );

      expect(finishesOf(recorded)).toMatchObject([{ payload: { queue_wait_ms: 11 } }]);
    });

    it('does not report a name in the bar for a song that came with no title', async () => {
      const { receive, service, recorded } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      const { data, ...head } = acquisitionStartedFrameFactory.build();

      await receive({ ...head, data: { ...data, title: null } });

      expect(service.getState().items).toMatchObject([{ trackId: 'track-1', title: null }]);
      expect(typesOf(recorded.events)).toContain('status_shown');
      expect(typesOf(recorded.events)).not.toContain('download_bar_shows_track_name');
    });

    function tapRetry(recorded: Connected['recorded']): void {
      const { telemetry } = recorded;
      telemetry.record(holdStarted(telemetry, beginRetryTapped(telemetry.journeyEnv), 'track-1'));
    }

    function finishesOf(recorded: Connected['recorded']) {
      return recorded.events.filter((event) => event.type === 'acquire_finished');
    }

    it('does not end a retry with a slow answer about the failure before it', async () => {
      const answer = deferred<TrackStatusReport>();
      const { service, receive, script, recorded } = connected([{ kind: 'started' }]);
      script.reports.push(answer.promise, READY_REPORT);
      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
      tapRetry(recorded);
      await service.retry('track-1');
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      expect(script.statusAsked).toEqual(['track-1']);

      answer.resolve({ status: 'failed', reason: 'download_failed', facts: null });
      await flushPromises();
      expect(finishesOf(recorded)).toEqual([]);
      await receive(acquisitionCompletedFrameFactory.build());

      expect(finishesOf(recorded)).toMatchObject([{ payload: { playable: true, failed: false } }]);
    });

    it('ends a retry at its next event when the server says it still runs', async () => {
      const { service, receive, script, recorded } = connected([{ kind: 'started' }]);
      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
      tapRetry(recorded);
      await service.retry('track-1');
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      script.reports.push(PENDING_REPORT, READY_REPORT);

      await receive(acquisitionFailedFrameFactory.build());
      expect(finishesOf(recorded)).toEqual([]);
      await receive(acquisitionCompletedFrameFactory.build());

      expect(finishesOf(recorded)).toMatchObject([{ payload: { playable: true, failed: false } }]);
    });

    it('ends the newest retry, not an older one that a slow answer says is still running', async () => {
      const slow = deferred<TrackStatusReport>();
      const { service, receive, script, recorded } = connected([
        { kind: 'started' },
        { kind: 'started' },
      ]);
      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
      tapRetry(recorded);
      await service.retry('track-1');
      script.reports.push(slow.promise, READY_REPORT);
      await receive(acquisitionFailedFrameFactory.build());
      tapRetry(recorded);
      await service.retry('track-1');
      const taps = recorded.events.filter((event) => event.type === 'retry_tapped');

      expect(script.asked).toEqual(['track-1', 'track-1']);
      expect(script.statusAsked).toEqual(['track-1', 'track-1']);
      slow.resolve(PENDING_REPORT);
      await flushPromises();
      await receive(acquisitionCompletedFrameFactory.build());

      expect(taps).toHaveLength(FIRST_AND_SECOND);
      expect(finishesOf(recorded).map((event) => event.correlation_id)).toEqual([
        taps.at(-1)?.correlation_id,
      ]);
    });

    it('still reports the finish from the frame when the status call fails', async () => {
      const { receive, script, recorded, about } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push(new Error('status down'));

      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );

      expect(about('track-1')).toHaveLength(ONE_CALL);
      expect(typesOf(recorded.events)).toEqual(
        expect.arrayContaining(['track_playable', 'acquire_finished']),
      );
    });

    it('reports the reason of the live failure when the status call fails', async () => {
      const { receive, script, recorded, about } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push(new Error('status down'));

      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());

      expect(about('track-1')).toHaveLength(ONE_CALL);
      expect(finishesOf(recorded)).toMatchObject([{ payload: { failure_reason: 'no_source' } }]);
    });

    it('reports no playable song and no finish while the status says the track is still pending', async () => {
      const { receive, script, recorded } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      script.reports.push(PENDING_REPORT);

      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );

      expect(script.statusAsked).toEqual(['track-1']);
      expect(typesOf(recorded.events)).not.toContain('track_playable');
      expect(finishesOf(recorded)).toEqual([]);
    });

    it('asks once for a song whose end a status answer told, and reports from that answer', async () => {
      const { receive, script, recorded } = connected();
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      await receive(acquisitionStartedFrameFactory.build());
      script.reports.push(READY_REPORT);

      await receive(resyncFrameFactory.build());

      expect(script.statusAsked).toEqual(['track-1']);
      expect(recorded.events.find((event) => event.type === 'track_playable')).toMatchObject({
        payload: { queue_wait_ms: 11, store_ms: 17 },
      });
    });
  });

  describe('a retry that breaks on a bug', () => {
    const FAILED_DOWNLOAD = [
      acquisitionStartedFrameFactory.build(),
      acquisitionFailedFrameFactory.build(),
    ];

    it('puts the row back to failed for one more hold each time', async () => {
      const { service, clock, receive } = connected([
        new RangeError('a bug'),
        new RangeError('again'),
      ]);
      await receive(...FAILED_DOWNLOAD);
      clock.advance(FAILED_HOLD_MS - 1);

      await service.retry('track-1');
      expect(service.getState().items).toMatchObject([{ phase: 'failed' }]);
      clock.advance(FAILED_HOLD_MS - 1);
      await service.retry('track-1');
      clock.advance(FAILED_HOLD_MS - 1);

      expect(service.getState().items).toMatchObject([{ phase: 'failed' }]);
      clock.advance(1);
      expect(service.getState().items).toEqual([]);
    });

    it('is started by the server when it is sent again', async () => {
      const { service, receive } = connected([new RangeError('a bug'), { kind: 'started' }]);
      await receive(...FAILED_DOWNLOAD);
      await service.retry('track-1');

      const second = await service.retry('track-1');

      expect(second).toEqual({ kind: 'started' });
      expect(service.getState().items).toMatchObject([{ phase: 'finding' }]);
    });

    it('leaves the retry of the next account waiting when the one before breaks after sign-out', async () => {
      const [old, next] = [deferred<Error>(), deferred<RetryOutcome>()];
      const { service, stop, receive } = connected(
        [old.promise.then((error) => Promise.reject(error)), next.promise],
        { kind: 'live' },
      );
      await receive(...FAILED_DOWNLOAD);
      const sent = service.retry('track-1');
      stop();
      service.connect();
      await receive(...FAILED_DOWNLOAD);
      const waiting = service.retry('track-1');

      old.resolve(new RangeError('a bug'));
      await sent;

      expect(phases(service)).toEqual({ 'track-1': 'retrying' });
      next.resolve({ kind: 'started' });
      await waiting;
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
    });
  });

  describe('what goes wrong is logged', () => {
    it('names the song whose usage cannot be reported, and loses no news of it', async () => {
      const { service, receive, reporting, script, warnings } = connected();
      reporting.isBroken = true;

      await receive(acquisitionStartedFrameFactory.build());

      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      expect(script.statusAsked).toEqual([]);
      expect(warnings).toEqual(['[download] reporting the usage of track track-1 failed']);
    });

    it('logs a retry that breaks on a bug once, and answers with a refusal the screen can word', async () => {
      const bug = new RangeError('a bug in the client');
      const { service, receive, about } = connected([bug]);
      await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());

      const outcome = await service.retry('track-1');

      expect(outcome).toEqual({ kind: 'refused', refusal: 'unknown' });
      expect(about('track-1').map(({ details }) => details)).toEqual([[bug]]);
    });

    it('names the track and keeps the error when a finished song cannot be checked', async () => {
      const refusal = new ApiError(SERVER_ERROR, 'broken', 'internal', 'corr-9');
      const { script, receive, about } = connected();
      script.reports.push(refusal);

      await receive(acquisitionCompletedFrameFactory.build());

      expect(about('track-1').map(({ details }) => details)).toEqual([[refusal]]);
    });

    it('names the track and keeps the error when a poll cannot be answered', async () => {
      const refusal = new ApiError(SERVER_ERROR, 'broken', 'internal', 'corr-9');
      const { script, clock, wire, receive, about } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      script.reports.push(refusal);
      wire.streams[0]?.end();
      await flushPromises();

      clock.advance(POLL_DOWN_MS);
      await flushPromises();

      expect(about('track-1').map(({ details }) => details)).toEqual([[refusal]]);
    });
  });

  describe('two places can follow at once', () => {
    it('follows one stream, and keeps its rows until both callers have left', async () => {
      const { service, wire, stop, receive } = connected();
      const stopSecond = service.connect();
      await receive(acquisitionStartedFrameFactory.build());

      stop();
      stop();
      await receive(acquisitionProgressFrameFactory.build());

      expect(wire.requests).toHaveLength(ONE_CALL);
      expect(phases(service)).toEqual({ 'track-1': 'downloading' });
      stopSecond();
      expect(phases(service)).toEqual({});
      expect(wire.requests[0]?.signal.aborted).toBe(true);
    });
  });
});
