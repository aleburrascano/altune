import { connected, pass, phases } from '@features/download/__tests__/connectedDownloads';
import type { ListedTrack } from '@features/download/core/lifecycle';
import type { RunningTracks } from '@features/download/ports/downloadPorts';
import { holdSaveRequested } from '@shared/telemetry';
import type { OpenStep } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  replaceFailedFrameFactory,
  trackDeletedFrameFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const FIRST_LIGHT: ListedTrack = {
  trackId: 'track-1',
  phase: 'finding',
  names: { title: 'First Light', artist: 'Ada Artist' },
};
const RECONNECT_MS = 1_000;
const ONCE = 1;
const TWICE = 2;
const THRICE = 3;
const NEVER = 0;
const LIVE: OpenStep = { kind: 'live' };

function reloaded(...steps: readonly OpenStep[]) {
  const harness = connected([], ...steps);
  async function streamSpeaks(): Promise<void> {
    await flushPromises();
    harness.wire.streams.at(-1)?.push(':ok\n\n');
    await flushPromises();
  }
  async function comesBack(): Promise<void> {
    harness.wire.streams.at(-1)?.end();
    await flushPromises();
    await pass(harness, RECONNECT_MS);
    await streamSpeaks();
  }
  return { ...harness, streamSpeaks, comesBack };
}

function failureOf(trackId: string) {
  return acquisitionFailedFrameFactory.build({
    data: { track_id: trackId, reason: 'no_match_found' },
  });
}

describe('the songs that already run when the stream opens', () => {
  it('shows each one with its title and artist before any live update', async () => {
    const { service, script, streamSpeaks } = reloaded();
    const names = { title: 'Second Wind', artist: 'Ada Artist' };
    script.lists.push([FIRST_LIGHT, { trackId: 'track-2', phase: 'downloading', names }]);

    await streamSpeaks();

    expect(service.getState().items).toEqual([
      {
        trackId: 'track-1',
        phase: 'finding',
        title: 'First Light',
        artist: 'Ada Artist',
        error: null,
      },
      {
        trackId: 'track-2',
        phase: 'downloading',
        title: 'Second Wind',
        artist: 'Ada Artist',
        error: null,
      },
    ]);
  });

  it('asks only once the stream is open, so no update falls between the two', async () => {
    const { script, streamSpeaks } = reloaded();
    await flushPromises();
    expect(script.listsAsked()).toBe(NEVER);

    await streamSpeaks();

    expect(script.listsAsked()).toBe(ONCE);
  });

  it('asks again each time the stream is back', async () => {
    const harness = reloaded(LIVE);
    await harness.streamSpeaks();
    harness.script.lists.push([FIRST_LIGHT]);
    harness.wire.streams[0]?.end();
    await flushPromises();
    await pass(harness, RECONNECT_MS);

    await harness.streamSpeaks();

    expect(harness.script.listsAsked()).toBe(TWICE);
    expect(phases(harness.service)).toEqual({ 'track-1': 'finding' });
  });

  it('keeps what a live update said while the list was being read', async () => {
    const answer = deferred<readonly ListedTrack[]>();
    const { service, script, receive } = connected();
    script.lists.push(answer.promise);
    await receive(acquisitionProgressFrameFactory.build());

    answer.resolve([FIRST_LIGHT, { ...FIRST_LIGHT, trackId: 'track-2' }]);
    await flushPromises();

    expect(phases(service)).toEqual({ 'track-1': 'downloading', 'track-2': 'finding' });
  });

  it('shows no song that was deleted while the list was being read', async () => {
    const answer = deferred<readonly ListedTrack[]>();
    const { service, script, receive } = connected();
    script.lists.push(answer.promise);
    await receive(trackDeletedFrameFactory.build());

    answer.resolve([FIRST_LIGHT, { ...FIRST_LIGHT, trackId: 'track-2' }]);
    await flushPromises();

    expect(phases(service)).toEqual({ 'track-2': 'finding' });
  });

  it('clears the failure of a song that was retried on another device', async () => {
    const { service, script, receive, comesBack } = reloaded(LIVE);
    await receive(failureOf('track-1'));
    expect(phases(service)).toEqual({ 'track-1': 'failed' });
    script.lists.push([FIRST_LIGHT]);

    await comesBack();

    expect(service.getState().items).toEqual([
      {
        trackId: 'track-1',
        phase: 'finding',
        title: 'First Light',
        artist: 'Ada Artist',
        error: null,
      },
    ]);
  });

  it('does not bring back a song that was dismissed', async () => {
    const { service, script, receive, comesBack } = reloaded(LIVE);
    await receive(failureOf('track-1'), failureOf('track-2'));
    service.dismiss('track-1');
    script.lists.push([FIRST_LIGHT, { ...FIRST_LIGHT, trackId: 'track-2' }]);

    await comesBack();

    expect(phases(service)).toEqual({ 'track-2': 'finding' });
  });

  it('keeps a failure that comes while the list is being read', async () => {
    const answer = deferred<readonly ListedTrack[]>();
    const { service, script, receive } = connected();
    script.lists.push(answer.promise);
    await receive(failureOf('track-1'));

    answer.resolve([FIRST_LIGHT]);
    await flushPromises();

    expect(phases(service)).toEqual({ 'track-1': 'failed' });
  });

  it('takes no answer to an earlier question once it has asked again', async () => {
    const early = deferred<readonly ListedTrack[]>();
    const harness = reloaded(LIVE);
    harness.script.lists.push(early.promise, [{ ...FIRST_LIGHT, trackId: 'track-2' }]);
    await harness.streamSpeaks();
    harness.wire.streams[0]?.end();
    await flushPromises();
    await pass(harness, RECONNECT_MS);
    await harness.streamSpeaks();

    early.resolve([FIRST_LIGHT]);
    await flushPromises();

    expect(phases(harness.service)).toEqual({ 'track-2': 'finding' });
  });

  it('goes on with live updates alone when the list cannot be read, and says so once', async () => {
    const { service, script, logged, streamSpeaks, receive } = reloaded();
    const down = new Error('the list is down');
    script.lists.push(down);

    await streamSpeaks();
    await receive(acquisitionProgressFrameFactory.build());

    expect(phases(service)).toEqual({ 'track-1': 'downloading' });
    expect(logged).toEqual([
      { message: '[download] reading the running downloads failed', details: [down] },
    ]);
  });

  it.each<[string, readonly ListedTrack[] | Error]>([
    ['names a song', [FIRST_LIGHT]],
    ['is an error', new Error('the session is gone')],
  ])('changes and logs nothing when the answer after sign-out %s', async (_what, answer) => {
    const reply = deferred<readonly ListedTrack[] | Error>();
    const { service, script, stop, warnings, streamSpeaks } = reloaded();
    script.lists.push(
      reply.promise.then((given) => (given instanceof Error ? Promise.reject(given) : given)),
    );
    await streamSpeaks();
    expect(script.listsAsked()).toBe(ONCE);

    stop();
    reply.resolve(answer);
    await flushPromises();

    expect(service.getState().items).toEqual([]);
    expect(warnings).toEqual([]);
  });

  describe('when the server runs more songs than it lists', () => {
    const SECOND: ListedTrack = { ...FIRST_LIGHT, trackId: 'track-2' };
    const THIRD: ListedTrack = { ...FIRST_LIGHT, trackId: 'track-3' };
    const FOURTH: ListedTrack = { ...FIRST_LIGHT, trackId: 'track-4' };

    async function listedInPart() {
      const harness = reloaded(LIVE);
      harness.script.lists.push({ tracks: [FIRST_LIGHT, SECOND], hasMore: true, total: 3 });
      await harness.streamSpeaks();
      expect(harness.service.getState().hasMore).toBe(true);
      return harness;
    }

    it.each([
      ['is downloaded', acquisitionCompletedFrameFactory.build()],
      ['fails', failureOf('track-1')],
      ['keeps its old audio', replaceFailedFrameFactory.build()],
      ['is deleted', trackDeletedFrameFactory.build()],
    ])('reads the next songs when one %s, until it shows them all', async (_what, end) => {
      const { service, script, receive } = await listedInPart();
      script.lists.push({ tracks: [SECOND, THIRD], hasMore: false, total: 2 });

      await receive(end);

      expect(script.listsAsked()).toBe(TWICE);
      expect(phases(service)).toMatchObject({ 'track-2': 'finding', 'track-3': 'finding' });
      expect(service.getState().hasMore).toBe(false);
    });

    it('stops reading once it shows them all', async () => {
      const { script, receive } = await listedInPart();
      await receive(failureOf('track-1'));

      await receive(failureOf('track-2'));

      expect(script.listsAsked()).toBe(TWICE);
    });

    it('reads once more, not once for each, when many songs end during a read', async () => {
      const answer = deferred<RunningTracks>();
      const { service, script, receive } = await listedInPart();
      script.lists.push(answer.promise, { tracks: [THIRD, FOURTH], hasMore: true, total: 3 });
      await receive(failureOf('track-1'));
      await receive(failureOf('track-2'), failureOf('track-8'), failureOf('track-9'));
      expect(script.listsAsked()).toBe(TWICE);

      answer.resolve({ tracks: [THIRD], hasMore: true, total: 5 });
      await flushPromises();

      expect(script.listsAsked()).toBe(THRICE);
      expect(phases(service)).toMatchObject({ 'track-3': 'finding', 'track-4': 'finding' });
    });

    it('reads again at the next end when a read fails', async () => {
      const { service, script, receive } = await listedInPart();
      script.lists.push(new Error('the list is down'));
      await receive(failureOf('track-1'));
      expect(service.getState().hasMore).toBe(true);

      await receive(failureOf('track-9'));

      expect(script.listsAsked()).toBe(THRICE);
      expect(service.getState().hasMore).toBe(false);
    });

    it('says nothing of more once no song on the screen runs', async () => {
      const { service, script, receive } = await listedInPart();
      script.lists.push(new Error('the list is down'), new Error('the list is down'));

      await receive(failureOf('track-1'), failureOf('track-2'));

      expect(service.getState().hasMore).toBe(false);
    });

    it.each([
      ['nothing is missing when the songs left out already have a row', { total: 3 }, false],
      [
        'songs are missing when a queued-again song has a row and another has none',
        { total: 4 },
        true,
      ],
    ])('knows that %s', async (_what, { total }, isMissingSome) => {
      const { service, script, receive } = await listedInPart();
      script.lists.push({ tracks: [THIRD, FOURTH], hasMore: true, total });

      await receive(failureOf('track-2'));

      expect(phases(service)).toMatchObject({ 'track-1': 'finding', 'track-4': 'finding' });
      expect(service.getState().hasMore).toBe(isMissingSome);
    });

    it('still knows that songs are missing while a finished one keeps its row', async () => {
      const { service, script, receive } = await listedInPart();
      script.lists.push({ tracks: [SECOND, THIRD], hasMore: true, total: 3 });

      await receive(acquisitionCompletedFrameFactory.build());

      expect(phases(service)).toMatchObject({ 'track-1': 'finishing' });
      expect(service.getState().hasMore).toBe(true);
    });

    it('reads again when a song without a row is deleted', async () => {
      const { service, script, receive } = await listedInPart();
      script.lists.push([FIRST_LIGHT, SECOND]);

      await receive(trackDeletedFrameFactory.build({ data: { track_id: 'track-3' } }));

      expect(script.listsAsked()).toBe(TWICE);
      expect(service.getState().hasMore).toBe(false);
    });

    it('keeps a failed replace when the server still lists the song', async () => {
      const { service, script, receive } = await listedInPart();
      script.lists.push({ tracks: [FIRST_LIGHT, SECOND], hasMore: true, total: 3 });

      await receive(replaceFailedFrameFactory.build());

      expect(phases(service)).toMatchObject({ 'track-1': 'failed' });
    });

    it('keeps a failed replace that came during a read when the next read lists the song', async () => {
      const answer = deferred<RunningTracks>();
      const { service, script, receive } = await listedInPart();
      const listed = { tracks: [FIRST_LIGHT, THIRD], hasMore: true, total: 3 };
      script.lists.push(answer.promise, listed);
      await receive(failureOf('track-2'), replaceFailedFrameFactory.build());

      answer.resolve(listed);
      await flushPromises();

      expect(script.listsAsked()).toBe(THRICE);
      expect(phases(service)).toMatchObject({ 'track-1': 'failed' });
    });

    it.each(['after', 'during'])(
      'finds the missing songs again when an end that the gap hid is told %s the read',
      async (moment) => {
        const answer = deferred<RunningTracks>();
        const { service, script, receive, comesBack } = await listedInPart();
        const listed = { tracks: [SECOND, THIRD], hasMore: true, total: 3 };
        script.lists.push(answer.promise, listed, listed);
        await comesBack();
        if (moment === 'during') await receive(failureOf('track-9'));
        answer.resolve(listed);
        await flushPromises();

        await receive(failureOf('track-1'));

        expect(script.listsAsked()).toBeGreaterThan(TWICE);
        expect(phases(service)).toMatchObject({ 'track-2': 'finding', 'track-3': 'finding' });
        expect(service.getState().hasMore).toBe(true);
      },
    );

    it('takes the answer of the new stream, not of a read from before it', async () => {
      const late = deferred<RunningTracks>();
      const { service, script, receive, comesBack } = await listedInPart();
      script.lists.push(late.promise, [SECOND]);
      await receive(failureOf('track-1'));
      await comesBack();
      expect(service.getState().hasMore).toBe(false);

      late.resolve({ tracks: [THIRD], hasMore: true, total: 9 });
      await flushPromises();

      expect(phases(service)).toEqual({ 'track-1': 'failed', 'track-2': 'finding' });
      expect(service.getState().hasMore).toBe(false);
    });

    it('forgets it at sign-out', async () => {
      const { service, script, stop, wire, streamSpeaks } = await listedInPart();
      stop();
      expect(service.getState().hasMore).toBe(false);
      script.lists.push([FIRST_LIGHT]);

      service.connect();
      await streamSpeaks();

      expect(wire.streams).toHaveLength(TWICE);
      expect(service.getState()).toMatchObject({ hasMore: false, items: [{ phase: 'finding' }] });
    });
  });

  it('says nothing of more, and reads nothing more, when the server does not send its total', async () => {
    const { service, script, streamSpeaks, receive } = reloaded();
    script.lists.push({ tracks: [FIRST_LIGHT], hasMore: true, total: null });

    await streamSpeaks();
    expect(service.getState()).toMatchObject({ hasMore: false, items: [{ phase: 'finding' }] });
    await receive(acquisitionCompletedFrameFactory.build());

    expect(script.listsAsked()).toBe(ONCE);
  });

  it('says nothing of more for a whole list, though a listed song has just failed', async () => {
    const answer = deferred<RunningTracks>();
    const { service, script, receive } = connected();
    script.lists.push(answer.promise);
    await receive(failureOf('track-1'));

    const second = { ...FIRST_LIGHT, trackId: 'track-2' };
    answer.resolve({ tracks: [FIRST_LIGHT, second], hasMore: false, total: 2 });
    await flushPromises();

    expect(phases(service)).toEqual({ 'track-1': 'failed', 'track-2': 'finding' });
    expect(service.getState().hasMore).toBe(false);
  });

  it('reads nothing more when a song ends and the list was whole', async () => {
    const { script, streamSpeaks, receive } = reloaded();
    script.lists.push([FIRST_LIGHT]);
    await streamSpeaks();

    await receive(acquisitionCompletedFrameFactory.build());

    expect(script.listsAsked()).toBe(ONCE);
  });

  it('reports the name in the bar for a saved song that the list shows first, and only once', async () => {
    const { recorded, script, streamSpeaks, receive } = reloaded();
    recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
    script.lists.push([FIRST_LIGHT]);

    await streamSpeaks();
    function named(): number {
      return recorded.events.filter(({ type }) => type === 'download_bar_shows_track_name').length;
    }
    expect(named()).toBe(ONCE);
    await receive(
      acquisitionProgressFrameFactory.build(),
      acquisitionCompletedFrameFactory.build(),
    );

    expect(named()).toBe(ONCE);
  });
});
