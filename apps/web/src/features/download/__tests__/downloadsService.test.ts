import type { AcquisitionPort } from '@features/download';
import { createDownloadsService } from '@features/download';
import type { RetryOutcome } from '@features/download/core/retry';
import type { WireFrame } from '@testing/downloadFakes';
import { fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  resyncFrameFactory,
  trackDeletedFrameFactory,
} from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FAILED_HOLD_MS = 4_000;
const REFRESH_MS = 300;
const ONE_CALL = 1;
const NO_CALLS = 0;

interface RetryScript {
  readonly outcomes: RetryOutcome[];
  readonly asked: string[];
}

function acquisitionOf(script: RetryScript): AcquisitionPort {
  return {
    retry: (trackId) => {
      script.asked.push(trackId);
      const outcome = script.outcomes.shift();
      return Promise.resolve(outcome ?? { kind: 'refused', refusal: 'unknown' });
    },
  };
}

function connected(outcomes: RetryOutcome[] = []) {
  const clock = fakeScheduler();
  const wire = fakeOpener({ kind: 'live' });
  const script: RetryScript = { outcomes, asked: [] };
  const refreshes = { count: 0, fail: false };
  const service = createDownloadsService({
    opener: wire.opener,
    scheduler: clock.scheduler,
    acquisition: acquisitionOf(script),
    random: () => 0,
    now: () => 0,
    onLibraryChanged: () => {
      refreshes.count += 1;
      if (refreshes.fail) throw new Error('library refresh broke');
    },
  });
  const stop = service.connect();
  async function receive(...frames: readonly WireFrame[]) {
    await flushPromises();
    wire.streams[0]?.push(frames.map(sseText).join(''));
    await flushPromises();
  }
  return { service, clock, wire, script, refreshes, stop, receive };
}

function phases(service: ReturnType<typeof connected>['service']): Record<string, string> {
  return Object.fromEntries(
    Object.values(service.getState().lifecycle.entries).map((entry) => [
      entry.trackId,
      entry.phase,
    ]),
  );
}

describe('DownloadsService events', () => {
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

  it('keeps a failed track visible while another still downloads, then removes it', async () => {
    const { service, clock, receive } = connected();
    await receive(
      acquisitionStartedFrameFactory.build(),
      acquisitionStartedFrameFactory.build({
        id: 'evt-8',
        data: { track_id: 'track-2', title: 'Second', artist: 'Ada Artist' },
      }),
      acquisitionFailedFrameFactory.build(),
    );

    clock.advance(FAILED_HOLD_MS);
    expect(phases(service)).toEqual({ 'track-1': 'failed', 'track-2': 'finding' });
    await receive(
      acquisitionCompletedFrameFactory.build({
        data: { track_id: 'track-2', audio_ref: 'audio/2.m4a' },
      }),
    );
    clock.advance(FAILED_HOLD_MS);

    expect(phases(service)['track-1']).toBeUndefined();
  });

  it('forgets a deleted track', async () => {
    const { service, receive } = connected();
    await receive(acquisitionStartedFrameFactory.build(), trackDeletedFrameFactory.build());

    expect(phases(service)).toEqual({});
  });

  it('ignores a frame type it does not know and a progress stage it does not know', async () => {
    const { service, receive } = connected();
    await receive(
      acquisitionStartedFrameFactory.build(),
      { id: 'x1', event: 'track_teleported', data: { track_id: 'track-1' } },
      {
        ...acquisitionProgressFrameFactory.build(),
        data: { track_id: 'track-1', stage: 'transcode' },
      },
    );

    expect(phases(service)).toEqual({ 'track-1': 'finding' });
  });

  it('shows the stream as live once bytes arrive and as down when it drops', async () => {
    const { service, wire, receive } = connected();
    expect(service.getState().stream).toBe('connecting');
    await receive(acquisitionStartedFrameFactory.build());
    expect(service.getState().stream).toBe('live');

    wire.streams[0]?.end();
    await flushPromises();

    expect(service.getState().stream).toBe('down');
  });
});

describe('DownloadsService library refresh', () => {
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

  it('does not refresh for progress alone', async () => {
    const { clock, refreshes, receive } = connected();
    await receive(acquisitionProgressFrameFactory.build());

    clock.advance(REFRESH_MS);

    expect(refreshes.count).toBe(NO_CALLS);
  });

  it('keeps following events when the refresh callback throws', async () => {
    const { service, clock, refreshes, receive } = connected();
    refreshes.fail = true;
    await receive(acquisitionStartedFrameFactory.build());
    clock.advance(REFRESH_MS);

    await receive(acquisitionProgressFrameFactory.build());

    expect(phases(service)).toEqual({ 'track-1': 'downloading' });
  });
});

describe('DownloadsService sign-out', () => {
  it('aborts the stream, clears every entry and leaves no timer behind', async () => {
    const { service, clock, wire, stop, receive } = connected();
    await receive(acquisitionStartedFrameFactory.build(), acquisitionCompletedFrameFactory.build());

    stop();
    await flushPromises();

    expect(wire.requests[0]?.signal.aborted).toBe(true);
    expect(service.getState().lifecycle.entries).toEqual({});
    expect(service.getState().lifecycle.statuses).toEqual({});
    expect(clock.pending()).toBe(NO_CALLS);
  });
});

describe('DownloadsService retry', () => {
  const failedTrack = acquisitionFailedFrameFactory.build();

  it('restarts a failed entry when the server accepts the retry, and refreshes the library', async () => {
    const { service, clock, refreshes, script, receive } = connected([{ kind: 'started' }]);
    await receive(acquisitionStartedFrameFactory.build(), failedTrack);

    const outcome = await service.retry('track-1');

    expect(outcome).toEqual({ kind: 'started' });
    expect(script.asked).toEqual(['track-1']);
    expect(phases(service)).toEqual({ 'track-1': 'finding' });
    clock.advance(REFRESH_MS);
    expect(refreshes.count).toBe(ONE_CALL);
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

  it('sends one request when asked twice for the same track at once', async () => {
    const { service, script, receive } = connected([{ kind: 'started' }]);
    await receive(acquisitionStartedFrameFactory.build(), failedTrack);

    const results = await Promise.all([service.retry('track-1'), service.retry('track-1')]);

    expect(script.asked).toEqual(['track-1']);
    expect(results[0]).toBe(results[1]);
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
