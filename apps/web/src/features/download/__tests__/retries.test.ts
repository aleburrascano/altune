import { connected, phases } from '@features/download/__tests__/connectedDownloads';
import type { RetryOutcome, RetryRefusal } from '@features/download/core/retry';
import { acquisitionFailedFrameFactory, acquisitionStartedFrameFactory } from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const REFRESH_MS = 300;

describe('a second Retry of a song', () => {
  async function failedAgainWhileTheFirstRetryWaits() {
    const [first, second] = [deferred<RetryOutcome>(), deferred<RetryOutcome>()];
    const harness = connected([first.promise, second.promise]);
    const { service, clock, script, receive } = harness;
    await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
    void service.retry('track-1');
    await receive(
      acquisitionStartedFrameFactory.build({ id: 'evt-8' }),
      acquisitionFailedFrameFactory.build({ id: 'evt-9' }),
    );
    expect(phases(service)).toEqual({ 'track-1': 'failed' });
    const secondTap = service.retry('track-1');
    expect(script.asked).toEqual(['track-1', 'track-1']);
    clock.advance(REFRESH_MS);
    return { ...harness, first, second, secondTap };
  }

  it('is sent again when the song failed again before the first retry was answered', async () => {
    const { service, second, secondTap } = await failedAgainWhileTheFirstRetryWaits();
    expect(phases(service)).toEqual({ 'track-1': 'retrying' });

    second.resolve({ kind: 'refused', refusal: 'timeout' });

    expect(await secondTap).toEqual({ kind: 'refused', refusal: 'timeout' });
    expect(service.getState().items).toMatchObject([
      { phase: 'failed', error: { refusal: 'timeout' } },
    ]);
  });

  it('keeps its own answer when the retry before it is accepted later', async () => {
    const { service, clock, refreshes, first, second, secondTap } =
      await failedAgainWhileTheFirstRetryWaits();
    const reloadsBefore = refreshes.count;
    second.resolve({ kind: 'refused', refusal: 'timeout' });
    await secondTap;

    first.resolve({ kind: 'started' });
    await flushPromises();
    clock.advance(REFRESH_MS);

    expect(service.getState().items).toMatchObject([
      { phase: 'failed', error: { refusal: 'timeout' } },
    ]);
    expect(refreshes.count - reloadsBefore).toBe(1);
  });

  it.each<[string, RetryOutcome, number]>([
    ['accepted, which still reloads the library', { kind: 'started' }, 1],
    ['refused', { kind: 'refused', refusal: 'paused' }, 0],
  ])('waits for its own answer when the retry before it is %s', async (_what, outcome, reloads) => {
    const { service, clock, script, refreshes, first } = await failedAgainWhileTheFirstRetryWaits();
    const reloadsBefore = refreshes.count;

    first.resolve(outcome);
    await flushPromises();
    clock.advance(REFRESH_MS);

    expect(phases(service)).toEqual({ 'track-1': 'retrying' });
    expect(refreshes.count - reloadsBefore).toBe(reloads);
    void service.retry('track-1');
    expect(script.asked).toEqual(['track-1', 'track-1']);
  });
});

describe('the library after a refused Retry', () => {
  it.each<[string, RetryRefusal, number]>([
    ['is read again when the song is no longer in it', 'not-found', 1],
    ['is left alone when downloads are paused', 'paused', 0],
  ])('%s', async (_what, refusal, reads) => {
    const { service, clock, refreshes } = connected([{ kind: 'refused', refusal }]);

    await service.retry('track-1');
    clock.advance(REFRESH_MS);

    expect(refreshes.count).toBe(reads);
  });
});

describe('a song that is dismissed while its retry waits', () => {
  it.each<[string, RetryOutcome]>([
    ['accepted', { kind: 'started' }],
    ['refused', { kind: 'refused', refusal: 'timeout' }],
  ])('does not come back when the retry is %s later', async (_what, answer) => {
    const reply = deferred<RetryOutcome>();
    const { service, receive } = connected([reply.promise]);
    await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
    const outcome = service.retry('track-1');
    expect(phases(service)).toEqual({ 'track-1': 'retrying' });

    service.dismiss('track-1');
    expect(phases(service)).toEqual({});
    reply.resolve(answer);

    expect(await outcome).toEqual(answer);
    expect(phases(service)).toEqual({});
  });
});
