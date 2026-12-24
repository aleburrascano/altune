import type { Connected } from '@features/download/__tests__/connectedDownloads';
import {
  connected,
  PENDING_REPORT,
  pass,
  phases,
  READY_REPORT,
  reasons,
} from '@features/download/__tests__/connectedDownloads';
import type { RetryOutcome } from '@features/download/core/retry';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import { holdSaveRequested } from '@shared/telemetry';
import type { OpenStep } from '@testing/downloadFakes';
import { MISSING_TRACK } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  playlistRenamedFrameFactory,
  resyncFrameFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const ROUND_MS = 10_000;
const RECONNECT_MS = 1_000;
const REFRESH_MS = 300;
const AT_ONCE = 6;
const MOST_WAITING = 256;
const NO_CALLS = 0;
const ONE_CALL = 1;
const FIRST_AND_SECOND = 2;
const HEARTBEAT = ': ping\n\n';
const LIVE: OpenStep = { kind: 'live' };
const STATUS_DOWN = new Error('status down');

async function askedInVain(...later: readonly (TrackStatusReport | Error)[]): Promise<Connected> {
  const harness = connected();
  const { script, receive } = harness;
  await receive(acquisitionStartedFrameFactory.build());
  script.reports.push(STATUS_DOWN, ...later);
  await receive(resyncFrameFactory.build());
  expect(script.statusAsked).toEqual(['track-1']);
  expect(harness.about('track-1')).toHaveLength(ONE_CALL);
  return harness;
}

async function expectNextQuestionAfter10s(harness: Connected): Promise<void> {
  await pass(harness, ROUND_MS - 1);
  expect(harness.script.statusAsked).toEqual(['track-1']);
  await pass(harness, 1);
  expect(harness.script.statusAsked).toEqual(['track-1', 'track-1']);
}

describe('asking the server what became of a song', () => {
  describe('a running song whose events were lost', () => {
    it('is asked about at once and then every 10 s until one answer comes, and then no more', async () => {
      const harness = await askedInVain(STATUS_DOWN, PENDING_REPORT);
      const { script } = harness;

      await expectNextQuestionAfter10s(harness);
      await pass(harness, ROUND_MS);
      expect(script.statusAsked).toEqual(['track-1', 'track-1', 'track-1']);
      await pass(harness, ROUND_MS);
      await pass(harness, ROUND_MS);

      expect(script.statusAsked).toEqual(['track-1', 'track-1', 'track-1']);
    });

    it('is asked in the next round, not at once, when more events are lost after a failed question', async () => {
      const harness = await askedInVain(PENDING_REPORT);

      await harness.receive(resyncFrameFactory.build());

      await expectNextQuestionAfter10s(harness);
    });

    it('is asked once more, not twice, after two more gaps while an older question waits', async () => {
      const answer = deferred<TrackStatusReport>();
      const harness = connected();
      const { script, receive } = harness;
      script.reports.push(answer.promise, PENDING_REPORT, PENDING_REPORT);
      await receive(acquisitionStartedFrameFactory.build(), resyncFrameFactory.build());
      await receive(resyncFrameFactory.build(), resyncFrameFactory.build());

      answer.resolve(PENDING_REPORT);
      await pass(harness, ROUND_MS);
      await pass(harness, ROUND_MS);

      expect(script.statusAsked).toEqual(['track-1', 'track-1']);
    });

    it.each([
      [
        'fails with the reason the server gives',
        { status: 'failed', reason: 'storage_failed', attempt: null, facts: null } as const,
        { 'track-1': 'failed' },
        { 'track-1': 'storage_failed' },
      ],
      ['leaves the list when the server no longer knows it', MISSING_TRACK, {}, {}],
    ])('%s', async (_what, answer, rows, rowReasons) => {
      const { service, script, receive } = connected();
      await receive(acquisitionStartedFrameFactory.build());
      script.reports.push(answer);

      await receive(resyncFrameFactory.build());

      expect(phases(service)).toEqual(rows);
      expect(reasons(service)).toEqual(rowReasons);
    });

    it('is asked about again while the server says that its replace still runs, until it ended', async () => {
      const harness = connected();
      const { service, script, receive } = harness;
      await receive(acquisitionStartedFrameFactory.build());
      script.reports.push({ status: 'replacing' }, READY_REPORT);

      await receive(resyncFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      await expectNextQuestionAfter10s(harness);

      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
    });

    it('is settled by the answer that comes after a failed question', async () => {
      const harness = connected();
      const { script, receive, service } = harness;
      await receive(acquisitionStartedFrameFactory.build());
      script.reports.push(STATUS_DOWN, READY_REPORT);

      await receive(resyncFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      await pass(harness, ROUND_MS);

      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
    });

    it('is asked about again alone when another song got its answer', async () => {
      const harness = connected();
      const { script, receive } = harness;
      const second = { track_id: 'track-2', title: 'Second', artist: 'Ada Artist' };
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionStartedFrameFactory.build({ id: 'evt-2', data: second }),
      );
      script.reports.push(STATUS_DOWN, PENDING_REPORT);
      await receive(resyncFrameFactory.build());
      expect(script.statusAsked).toEqual(['track-1', 'track-2']);
      script.statusAsked.length = 0;

      await pass(harness, ROUND_MS);

      expect(script.statusAsked).toEqual(['track-1']);
    });

    it('leaves no timer when the person signs out before the next question', async () => {
      const { clock, stop } = await askedInVain();
      expect(clock.pending()).toBeGreaterThan(NO_CALLS);

      stop();

      expect(clock.pending()).toBe(NO_CALLS);
    });

    it('is asked no more once it failed live, and leaves no timer when the person signs out', async () => {
      const harness = await askedInVain();
      const { script, receive, clock, stop } = harness;
      await receive(acquisitionFailedFrameFactory.build());
      script.statusAsked.length = 0;

      await pass(harness, ROUND_MS);
      expect(script.statusAsked).toEqual([]);
      stop();

      expect(clock.pending()).toBe(NO_CALLS);
    });

    it('is not asked about, and reports no usage, when it already completed and only waits to leave', async () => {
      const { service, script, receive, recorded } = connected();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );
      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      script.statusAsked.length = 0;
      recorded.events.length = 0;
      script.reports.push(READY_REPORT);

      await receive(resyncFrameFactory.build());

      expect(script.statusAsked).toEqual([]);
      expect(recorded.events).toEqual([]);
    });
  });

  describe('a frame whose news is lost', () => {
    const CUT_COMPLETION = 'id: evt-9\nevent: track_acquisition_completed\ndata: {"track_id":\n\n';

    async function readyByNow(harness: Connected): Promise<void> {
      await harness.receive(acquisitionStartedFrameFactory.build());
      await pass(harness, REFRESH_MS);
      harness.refreshes.count = 0;
      harness.script.reports.push(READY_REPORT);
    }

    it.each<[string, (harness: Connected) => Promise<void>]>([
      [
        'it cannot be read',
        async ({ wire }) => {
          wire.streams.at(-1)?.push(CUT_COMPLETION);
          await flushPromises();
        },
      ],
      [
        'it names no song',
        async ({ receive }) => {
          await receive({ event: 'track_acquisition_completed', data: {} });
        },
      ],
      [
        'handling it breaks',
        async ({ refreshes, receive }) => {
          refreshes.fail = true;
          await receive(playlistRenamedFrameFactory.build());
        },
      ],
    ])(
      'is a gap when %s, so the song is asked about and the library reloads',
      async (_why, loseIt) => {
        const harness = connected();
        await readyByNow(harness);

        await loseIt(harness);
        await pass(harness, REFRESH_MS);

        expect(phases(harness.service)).toEqual({ 'track-1': 'finishing' });
        expect(harness.refreshes.count).toBe(ONE_CALL);
      },
    );
  });

  describe('events that are lost over and over', () => {
    const SONGS = 50;
    const GAPS = 50;
    const UNREADABLE = 'event: x\ndata: {"a\n\n';

    async function lose(harness: Connected): Promise<void> {
      harness.wire.streams.at(-1)?.push(UNREADABLE);
      await flushPromises();
    }

    it('ask about each running song at once for the first loss, and once more in the next round for the rest', async () => {
      const harness = connected();
      const { statusAsked } = harness.script;
      const starts = Array.from({ length: SONGS }, (_unused, index) => {
        const data = { track_id: `track-${String(index)}`, title: 'Song', artist: 'Ada Artist' };
        return acquisitionStartedFrameFactory.build({ data });
      });
      await harness.receive(...starts);

      for (let gap = 0; gap < GAPS; gap += 1) await lose(harness);
      expect(statusAsked).toHaveLength(SONGS);
      await pass(harness, ROUND_MS);
      expect(statusAsked).toHaveLength(SONGS + SONGS);
      await pass(harness, ROUND_MS);

      expect(statusAsked).toHaveLength(SONGS + SONGS);
      expect(new Set(statusAsked).size).toBe(SONGS);
    });

    it('reload the library once for the first loss, and once more after the next round for the rest', async () => {
      const harness = connected();
      await lose(harness);
      await pass(harness, REFRESH_MS);
      expect(harness.refreshes.count).toBe(ONE_CALL);

      for (let gone = REFRESH_MS; gone < ROUND_MS; gone += REFRESH_MS + REFRESH_MS) {
        await lose(harness);
        await pass(harness, REFRESH_MS + REFRESH_MS);
      }
      await pass(harness, REFRESH_MS);
      expect(harness.refreshes.count).toBe(ONE_CALL + ONE_CALL);
      await pass(harness, ROUND_MS);

      expect(harness.refreshes.count).toBe(ONE_CALL + ONE_CALL);
    });

    it('are asked about in the next round also when the stream drops and comes back before it', async () => {
      const harness = connected([], LIVE);
      await harness.receive(acquisitionStartedFrameFactory.build({ id: 'evt-41' }));
      await lose(harness);
      await lose(harness);
      harness.script.reports.push(READY_REPORT);

      harness.wire.streams.at(-1)?.end();
      await flushPromises();
      await pass(harness, RECONNECT_MS);
      await harness.receive(acquisitionProgressFrameFactory.build());
      expect(harness.wire.streams).toHaveLength(FIRST_AND_SECOND);
      expect(phases(harness.service)).toEqual({ 'track-1': 'downloading' });
      await pass(harness, ROUND_MS - RECONNECT_MS);

      expect(phases(harness.service)).toEqual({ 'track-1': 'finishing' });
    });
  });

  describe('a question that breaks after sign-out', () => {
    it('is not logged for the account that left', async () => {
      const answer = deferred<Error>();
      const { script, receive, stop, warnings } = connected();
      script.reports.push(answer.promise.then((error) => Promise.reject(error)));
      await receive(acquisitionStartedFrameFactory.build(), resyncFrameFactory.build());

      stop();
      answer.resolve(STATUS_DOWN);
      await flushPromises();

      expect(script.statusAsked).toEqual(['track-1']);
      expect(warnings).toEqual([]);
    });
  });

  describe('many songs to ask about at once', () => {
    const ALBUM = 250;
    const BROKEN = 1;

    async function askedAboutAlbum(harness: Connected) {
      const answers = Array.from({ length: ALBUM }, () => deferred<TrackStatusReport>());
      await harness.receive(
        ...answers.map((_answer, index) =>
          acquisitionStartedFrameFactory.build({
            id: `evt-${String(index)}`,
            data: { track_id: `track-${String(index)}`, title: 'Song', artist: 'Ada Artist' },
          }),
        ),
      );
      harness.script.reports.push(
        ...answers.map(({ promise }, index) =>
          index === BROKEN ? promise.then(() => Promise.reject(STATUS_DOWN)) : promise,
        ),
      );
      await harness.receive(resyncFrameFactory.build());
      return answers;
    }

    it('sends six requests at once, and the next one as each is answered or breaks', async () => {
      const harness = connected();
      const answers = await askedAboutAlbum(harness);
      expect(harness.script.statusAsked).toHaveLength(AT_ONCE);

      answers[0]?.resolve(PENDING_REPORT);
      await flushPromises();
      expect(harness.script.statusAsked).toHaveLength(AT_ONCE + 1);
      answers[BROKEN]?.resolve(PENDING_REPORT);
      await flushPromises();

      expect(harness.script.statusAsked).toHaveLength(AT_ONCE + 1 + 1);
    });

    it('asks about every song of an album in the end', async () => {
      const harness = connected();
      const answers = await askedAboutAlbum(harness);

      for (const answer of answers) {
        answer.resolve(PENDING_REPORT);
        await flushPromises();
      }

      expect(new Set(harness.script.statusAsked).size).toBe(ALBUM);
    });

    it('sends none of the waiting requests after sign-out', async () => {
      const harness = connected();
      const answers = await askedAboutAlbum(harness);

      harness.stop();
      answers[0]?.resolve(PENDING_REPORT);
      await flushPromises();

      expect(harness.script.statusAsked).toHaveLength(AT_ONCE);
    });
  });

  describe('a question that waits for its turn', () => {
    const WAITING = 6;
    const LAST = `track-${String(AT_ONCE + WAITING - 1)}`;

    function startOf(trackId: string) {
      const data = { track_id: trackId, title: 'Song', artist: 'Ada Artist' };
      return acquisitionStartedFrameFactory.build({ id: `evt-${trackId}`, data });
    }

    async function running(harness: Connected) {
      const answers = Array.from({ length: AT_ONCE + WAITING }, () =>
        deferred<TrackStatusReport>(),
      );
      await harness.receive(...answers.map((_answer, index) => startOf(`track-${String(index)}`)));
      harness.script.reports.push(...answers.map(({ promise }) => promise));
      return answers;
    }

    async function allAnswered(answers: Awaited<ReturnType<typeof running>>): Promise<void> {
      answers.forEach(({ resolve }) => {
        resolve(PENDING_REPORT);
      });
      for (let turn = 0; turn < WAITING; turn += 1) await flushPromises();
    }

    it('is never sent when its song has ended live by then, so the song is asked about once', async () => {
      const harness = connected();
      const answers = await running(harness);
      await harness.receive(resyncFrameFactory.build());
      expect(harness.script.statusAsked).toHaveLength(AT_ONCE);

      await harness.receive(acquisitionCompletedFrameFactory.build({ data: { track_id: LAST } }));
      expect(phases(harness.service)[LAST]).toBe('finishing');
      await allAnswered(answers);

      expect(harness.script.statusAsked.filter((trackId) => trackId === LAST)).toEqual([LAST]);
    });

    it('is never sent when its song failed and runs again since the retry', async () => {
      const harness = connected([{ kind: 'started' }]);
      const answers = await running(harness);
      await harness.receive(resyncFrameFactory.build());
      expect(harness.script.statusAsked).toHaveLength(AT_ONCE);

      await harness.receive(
        acquisitionFailedFrameFactory.build({ data: { track_id: LAST, reason: 'storage_failed' } }),
      );
      expect(phases(harness.service)[LAST]).toBe('failed');
      await harness.service.retry(LAST);
      await allAnswered(answers);

      expect(phases(harness.service)[LAST]).toBe('finding');
      expect(harness.script.statusAsked.filter((trackId) => trackId === LAST)).toEqual([LAST]);
    });

    it('is never sent when the stream is back by then and the server sends the rest', async () => {
      const harness = connected([], LIVE);
      const answers = await running(harness);
      harness.wire.streams.at(-1)?.fail(new Error('network down'));
      await flushPromises();
      await pass(harness, RECONNECT_MS);
      await pass(harness, ROUND_MS - RECONNECT_MS);
      expect(harness.script.statusAsked).toHaveLength(AT_ONCE);

      harness.wire.streams.at(-1)?.push(HEARTBEAT);
      await flushPromises();
      await allAnswered(answers);

      expect(harness.script.statusAsked).toHaveLength(AT_ONCE);
    });

    it('lets the question about a song that has just ended go first', async () => {
      const harness = connected();
      const answers = await running(harness);
      await harness.receive(startOf('track-new'), resyncFrameFactory.build());
      await harness.receive(
        acquisitionCompletedFrameFactory.build({ data: { track_id: 'track-new' } }),
      );
      expect(harness.script.statusAsked).toHaveLength(AT_ONCE);

      answers[0]?.resolve(PENDING_REPORT);
      await flushPromises();

      expect(harness.script.statusAsked.slice(AT_ONCE)).toEqual(['track-new']);
    });
  });

  describe('more songs that end at once than may be asked about', () => {
    const ENDS = 8;

    it('are asked about in the order they ended, and none any more after sign-out', async () => {
      const harness = connected();
      const answers = Array.from({ length: ENDS }, () => deferred<TrackStatusReport>());
      harness.script.reports.push(...answers.map(({ promise }) => promise));
      const ids = answers.map((_answer, index) => `track-${String(index)}`);
      await harness.receive(
        ...ids.map((trackId) =>
          acquisitionCompletedFrameFactory.build({ data: { track_id: trackId } }),
        ),
      );
      answers[0]?.resolve(READY_REPORT);
      await flushPromises();
      expect(harness.script.statusAsked).toEqual(ids.slice(0, AT_ONCE + 1));

      harness.stop();
      answers[1]?.resolve(READY_REPORT);
      await flushPromises();

      expect(harness.script.statusAsked).toEqual(ids.slice(0, AT_ONCE + 1));
    });

    it.each([
      ['wait as long as no more than 256 of them do', MOST_WAITING, []],
      [
        'let the oldest go when one more would wait, and its finish is still reported',
        MOST_WAITING + 1,
        ['track-6'],
      ],
    ])('%s', async (_what, waiting, letGo) => {
      const { script, receive, recorded, warnings } = connected();
      const ids = Array.from({ length: AT_ONCE + waiting }, (_unused, at) => `track-${String(at)}`);
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-6'));
      const neverAnswered = ids.map(() => deferred<TrackStatusReport>().promise);
      script.reports.push(...neverAnswered);

      await receive(
        ...ids.map((trackId) =>
          acquisitionCompletedFrameFactory.build({ data: { track_id: trackId } }),
        ),
      );

      expect(script.statusAsked).toEqual(ids.slice(0, AT_ONCE));
      expect(warnings).toEqual(
        letGo.map((id) => `[download] reading the status of track ${id} failed`),
      );
      const finishes = recorded.events.filter((event) => event.type === 'acquire_finished');
      expect(finishes).toHaveLength(letGo.length);
    });
  });

  describe('answers whose usage report or whose screen breaks', () => {
    it('leave their places to the next questions', async () => {
      const harness = connected();
      const { script, receive, recorded, reporting, warnings } = harness;
      const ends = Array.from({ length: AT_ONCE }, (_unused, index) => {
        const trackId = `track-${String(index)}`;
        recorded.telemetry.record(holdSaveRequested(recorded.telemetry, trackId));
        return acquisitionCompletedFrameFactory.build({ data: { track_id: trackId } });
      });
      const answers = ends.map(() => deferred<TrackStatusReport>());
      script.reports.push(...answers.map(({ promise }) => promise));
      await receive(...ends);

      reporting.isBroken = true;
      answers.forEach(({ resolve }) => {
        resolve(READY_REPORT);
      });
      await flushPromises();
      reporting.isBroken = false;
      expect(warnings).toHaveLength(AT_ONCE);
      const data = { track_id: 'track-new', title: 'Song', artist: 'Ada Artist' };
      await receive(acquisitionStartedFrameFactory.build({ data }), resyncFrameFactory.build());

      expect(script.statusAsked.slice(AT_ONCE)).toEqual(['track-new']);
    });

    async function brokenByTheScreen(): Promise<Connected> {
      const harness = connected([{ kind: 'started' }]);
      await harness.receive(acquisitionStartedFrameFactory.build());
      harness.script.reports.push({
        status: 'failed',
        reason: 'storage_failed',
        attempt: null,
        facts: null,
      });
      const leave = harness.service.subscribe(() => {
        leave();
        throw new Error('the screen broke');
      });
      await harness.receive(resyncFrameFactory.build());
      return harness;
    }

    it('are taken in when the screen breaks on them, and only the screen is logged', async () => {
      const { service, warnings } = await brokenByTheScreen();

      expect(phases(service)).toEqual({ 'track-1': 'failed' });
      expect(warnings).toEqual(['[download] a screen broke when it was told of a change (Error)']);
    });

    it('count as answered, so the song can be asked about again after its retry', async () => {
      const harness = await brokenByTheScreen();
      expect(harness.warnings).toHaveLength(ONE_CALL);
      await harness.service.retry('track-1');
      await pass(harness, ROUND_MS);
      harness.script.statusAsked.length = 0;

      await harness.receive(resyncFrameFactory.build());

      expect(harness.script.statusAsked).toEqual(['track-1']);
    });
  });

  describe('a song that is ready while the stream is down', () => {
    async function readyWhileDown(): Promise<Connected> {
      const harness = connected();
      await harness.receive(acquisitionStartedFrameFactory.build());
      await pass(harness, REFRESH_MS);
      harness.wire.streams.at(-1)?.end();
      await flushPromises();
      harness.refreshes.count = 0;
      harness.script.reports.push(READY_REPORT, READY_REPORT);
      return harness;
    }

    it('is finished, asked about once and reloads the library, also when reporting usage breaks', async () => {
      const harness = await readyWhileDown();
      harness.reporting.isBroken = true;

      await pass(harness, ROUND_MS);
      expect(harness.about('reporting the usage')).not.toEqual([]);
      expect(phases(harness.service)).toEqual({ 'track-1': 'finishing' });
      await pass(harness, ROUND_MS);

      expect(harness.script.statusAsked).toEqual(['track-1']);
      expect(harness.refreshes.count).toBe(ONE_CALL);
    });

    it('reloads the library also when the screen breaks as the answer is taken in', async () => {
      const harness = await readyWhileDown();
      const leave = harness.service.subscribe(() => {
        if (phases(harness.service)['track-1'] !== 'finishing') return;
        leave();
        throw new Error('the screen broke');
      });

      await pass(harness, ROUND_MS);
      await pass(harness, REFRESH_MS);

      expect(harness.about('a screen broke')).toHaveLength(ONE_CALL);
      expect(harness.refreshes.count).toBe(ONE_CALL);
    });
  });

  describe('a retry that waits while events are lost or the stream is down', () => {
    const FAILED = [acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build()];

    it('is asked about once the server has accepted it, so the end of its run is not missed', async () => {
      const reply = deferred<RetryOutcome>();
      const { service, script, receive } = connected([reply.promise]);
      await receive(...FAILED);
      script.statusAsked.length = 0;
      script.reports.push(READY_REPORT);

      const sent = service.retry('track-1');
      await receive(resyncFrameFactory.build());
      expect(script.statusAsked).toEqual([]);
      reply.resolve({ kind: 'started' });
      await sent;
      await flushPromises();

      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
    });

    it('is not asked about when it is accepted after a 10 s round went by, but in the next round', async () => {
      const reply = deferred<RetryOutcome>();
      const harness = connected([reply.promise]);
      const { service, script, receive } = harness;
      await receive(...FAILED);
      harness.wire.streams.at(-1)?.end();
      await flushPromises();
      script.statusAsked.length = 0;

      const sent = service.retry('track-1');
      await pass(harness, ROUND_MS);
      reply.resolve({ kind: 'started' });
      await sent;
      await flushPromises();
      expect(phases(service)).toEqual({ 'track-1': 'finding' });
      expect(script.statusAsked).toEqual([]);
      await pass(harness, ROUND_MS);

      expect(script.statusAsked).toEqual(['track-1']);
    });

    it('is not asked about when the server refuses it', async () => {
      const reply = deferred<RetryOutcome>();
      const harness = connected([reply.promise]);
      const { service, script, receive } = harness;
      await receive(...FAILED);
      script.statusAsked.length = 0;

      await pass(harness, REFRESH_MS);
      harness.refreshes.count = 0;
      const sent = service.retry('track-1');
      await receive(resyncFrameFactory.build());
      expect(phases(service)).toEqual({ 'track-1': 'retrying' });
      reply.resolve({ kind: 'refused', refusal: 'timeout' });
      await sent;
      await pass(harness, ROUND_MS);

      expect(harness.refreshes.count).toBe(ONE_CALL);
      expect(script.statusAsked).toEqual([]);
    });
  });

  describe('a connection that comes to life', () => {
    async function dropped(harness: Connected): Promise<void> {
      await flushPromises();
      harness.wire.streams.at(-1)?.end();
      await flushPromises();
      await pass(harness, RECONNECT_MS);
      harness.script.statusAsked.length = 0;
      harness.refreshes.count = 0;
    }

    async function heard(harness: Connected): Promise<void> {
      harness.wire.streams.at(-1)?.push(HEARTBEAT);
      await flushPromises();
      await pass(harness, REFRESH_MS);
    }

    it('asks about the running songs and reloads the library after a drop with no event to resume from', async () => {
      const harness = connected([], LIVE);
      const { script, refreshes, service, receive } = harness;
      await receive(acquisitionStartedFrameFactory.build({ id: '' }));
      await dropped(harness);
      script.reports.push(READY_REPORT);

      await heard(harness);

      expect(harness.wire.requests.map((request) => request.lastEventId)).toEqual(['', '']);
      expect(phases(service)).toEqual({ 'track-1': 'finishing' });
      expect(refreshes.count).toBe(ONE_CALL);
    });

    it('asks nothing and reloads no library when it resumes from the last event, as the server sends the rest', async () => {
      const harness = connected([], LIVE);
      await harness.receive(acquisitionStartedFrameFactory.build({ id: 'evt-41' }));
      await dropped(harness);

      await harness.receive(acquisitionProgressFrameFactory.build());
      await pass(harness, REFRESH_MS);

      expect(harness.wire.requests.map((request) => request.lastEventId)).toEqual(['', 'evt-41']);
      expect(phases(harness.service)).toEqual({ 'track-1': 'downloading' });
      expect(harness.script.statusAsked).toEqual([]);
      expect(harness.refreshes.count).toBe(NO_CALLS);
    });

    it('reloads no library when it is the very first', async () => {
      const harness = connected();

      await harness.receive(acquisitionProgressFrameFactory.build());
      await pass(harness, REFRESH_MS);

      expect(phases(harness.service)).toEqual({ 'track-1': 'downloading' });
      expect(harness.refreshes.count).toBe(NO_CALLS);
    });
  });
});
