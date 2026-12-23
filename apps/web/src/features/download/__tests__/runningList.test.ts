import { connected, pass, phases } from '@features/download/__tests__/connectedDownloads';
import type { ListedTrack } from '@features/download/core/lifecycle';
import { holdSaveRequested } from '@shared/telemetry';
import type { OpenStep } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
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
