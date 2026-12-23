import type { Connected } from '@features/download/__tests__/connectedDownloads';
import {
  connected,
  PENDING_REPORT,
  phases,
  READY_REPORT,
} from '@features/download/__tests__/connectedDownloads';
import type { RetryOutcome } from '@features/download/core/retry';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import {
  acquisitionFailedFrameFactory,
  acquisitionStartedFrameFactory,
  resyncFrameFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const ROUND_MS = 10_000;
const NO_CALLS = 0;
const STATUS_DOWN = new Error('status down');

async function pass(harness: Connected, ms: number): Promise<void> {
  harness.clock.advance(ms);
  await flushPromises();
}

describe('a running song whose events were lost', () => {
  it('is asked about every 10 s until one answer comes, and then no more', async () => {
    const harness = connected();
    const { script, receive } = harness;
    await receive(acquisitionStartedFrameFactory.build());
    script.reports.push(STATUS_DOWN, STATUS_DOWN, PENDING_REPORT);

    await receive(resyncFrameFactory.build());
    expect(script.statusAsked).toEqual(['track-1']);
    await pass(harness, ROUND_MS - 1);
    expect(script.statusAsked).toEqual(['track-1']);
    await pass(harness, 1);
    expect(script.statusAsked).toEqual(['track-1', 'track-1']);
    await pass(harness, ROUND_MS);
    expect(script.statusAsked).toEqual(['track-1', 'track-1', 'track-1']);
    await pass(harness, ROUND_MS);
    await pass(harness, ROUND_MS);

    expect(script.statusAsked).toEqual(['track-1', 'track-1', 'track-1']);
  });

  it('is settled by the answer that comes after a failed question', async () => {
    const harness = connected();
    const { script, receive, service } = harness;
    await receive(acquisitionStartedFrameFactory.build());
    script.reports.push(STATUS_DOWN, READY_REPORT);

    await receive(resyncFrameFactory.build());
    await pass(harness, ROUND_MS);

    expect(phases(service)).toEqual({ 'track-1': 'finishing' });
  });

  it('is asked again alone when another song got its answer', async () => {
    const harness = connected();
    const { script, receive } = harness;
    const second = { track_id: 'track-2', title: 'Second', artist: 'Ada Artist' };
    await receive(
      acquisitionStartedFrameFactory.build(),
      acquisitionStartedFrameFactory.build({ id: 'evt-2', data: second }),
    );
    script.reports.push(STATUS_DOWN, PENDING_REPORT);
    await receive(resyncFrameFactory.build());
    script.statusAsked.length = 0;

    await pass(harness, ROUND_MS);

    expect(script.statusAsked).toEqual(['track-1']);
  });

  it('is asked once more, not twice, after two gaps while an older question waits', async () => {
    const answer = deferred<TrackStatusReport>();
    const { script, receive } = connected();
    script.reports.push(answer.promise, PENDING_REPORT, PENDING_REPORT);
    await receive(acquisitionStartedFrameFactory.build(), resyncFrameFactory.build());
    await receive(resyncFrameFactory.build(), resyncFrameFactory.build());

    answer.resolve(PENDING_REPORT);
    await flushPromises();

    expect(script.statusAsked).toEqual(['track-1', 'track-1']);
  });

  it('is asked no more once it failed live, and leaves no timer when the person signs out', async () => {
    const harness = connected();
    const { script, receive, clock, stop } = harness;
    await receive(acquisitionStartedFrameFactory.build());
    script.reports.push(STATUS_DOWN);
    await receive(resyncFrameFactory.build());
    await receive(acquisitionFailedFrameFactory.build());
    script.statusAsked.length = 0;

    await pass(harness, ROUND_MS);
    expect(script.statusAsked).toEqual([]);
    stop();

    expect(clock.pending()).toBe(NO_CALLS);
  });

  it('leaves no timer when the person signs out before the next question', async () => {
    const { script, receive, clock, stop } = connected();
    await receive(acquisitionStartedFrameFactory.build());
    script.reports.push(STATUS_DOWN);
    await receive(resyncFrameFactory.build());

    stop();

    expect(clock.pending()).toBe(NO_CALLS);
  });
});

describe('a retry that waits while events are lost', () => {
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

  it('is not asked about when the server refuses it', async () => {
    const reply = deferred<RetryOutcome>();
    const harness = connected([reply.promise]);
    const { service, script, receive } = harness;
    await receive(...FAILED);
    script.statusAsked.length = 0;

    const sent = service.retry('track-1');
    await receive(resyncFrameFactory.build());
    reply.resolve({ kind: 'refused', refusal: 'timeout' });
    await sent;
    await pass(harness, ROUND_MS);

    expect(script.statusAsked).toEqual([]);
  });
});
