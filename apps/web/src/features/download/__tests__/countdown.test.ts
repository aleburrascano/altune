import type { Connected } from '@features/download/__tests__/connectedDownloads';
import { connected, phases } from '@features/download/__tests__/connectedDownloads';
import { refusalText } from '@features/download/core/retry';
import type { OpenStep } from '@testing/downloadFakes';
import {
  acquisitionFailedFrameFactory,
  acquisitionStartedFrameFactory,
  trackDeletedFrameFactory,
} from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const WAIT_MS = 45_000;
const HALF_SECOND_MS = 500;
const REFRESH_MS = 300;
const TWENTY_SECONDS_MS = 20_000;
const SILENCE_TIMER = 1;
const NO_TIMER = 0;
const LIVE: OpenStep = { kind: 'live' };

function words({ service }: Connected): string | null {
  const { items, now } = service.getState();
  const error = items.find(({ trackId }) => trackId === 'track-1')?.error;
  if (error?.kind !== 'download' || error.refusal === null) return null;
  return refusalText(error.refusal, now);
}

async function waiting(): Promise<Connected> {
  const refusal = { kind: 'cooling-down', waitMs: WAIT_MS } as const;
  const harness = connected([{ kind: 'refused', refusal }, { kind: 'started' }], LIVE);
  const other = { track_id: 'track-2', title: 'Second', artist: 'Ada Artist' };
  await harness.receive(
    acquisitionStartedFrameFactory.build({ data: other }),
    acquisitionFailedFrameFactory.build(),
  );
  await harness.service.retry('track-1');
  return harness;
}

describe('a wait that the server asks for before the next retry', () => {
  it('is counted down from the moment it ends, also in a tab that slept', async () => {
    const harness = await waiting();
    expect(words(harness)).toContain('45 seconds');

    harness.clock.sleep(TWENTY_SECONDS_MS + HALF_SECOND_MS);
    harness.clock.advance(0);
    expect(words(harness)).toContain('25 seconds');
    harness.clock.advance(HALF_SECOND_MS);

    expect(words(harness)).toContain('24 seconds');
  });

  it('is over at once in a tab that slept past its end', async () => {
    const harness = await waiting();

    harness.clock.sleep(WAIT_MS);
    harness.clock.advance(0);

    expect(words(harness)).toBe('This song was tried a moment ago. You can retry now.');
  });

  it('is told to the screen once a second, and never again once it is over', async () => {
    const harness = await waiting();
    const heard: (string | null)[] = [];
    harness.service.subscribe(() => heard.push(words(harness)));
    harness.clock.advance(WAIT_MS);
    const counted = new Set(heard);
    heard.length = 0;

    harness.clock.advance(HALF_SECOND_MS);

    expect(counted.size).toBe(WAIT_MS / (HALF_SECOND_MS + HALF_SECOND_MS));
    expect(heard).toEqual([]);
  });

  it.each([
    ['its song is retried', (harness: Connected) => harness.service.retry('track-1')],
    [
      'its song is deleted',
      (harness: Connected) => harness.receive(trackDeletedFrameFactory.build()),
    ],
  ])('leaves no timer when %s', async (_what, end) => {
    const harness = await waiting();
    harness.clock.advance(REFRESH_MS);
    expect(harness.clock.pending()).toBeGreaterThan(SILENCE_TIMER);

    await end(harness);
    harness.clock.advance(REFRESH_MS);

    expect(words(harness)).toBeNull();
    expect(harness.clock.pending()).toBe(SILENCE_TIMER);
  });

  it('leaves no timer at sign-out, and the next account hears nothing of it', async () => {
    const harness = await waiting();
    expect(harness.clock.pending()).toBeGreaterThan(SILENCE_TIMER);

    harness.stop();

    expect(harness.clock.pending()).toBe(NO_TIMER);
    harness.service.connect();
    await flushPromises();
    expect(harness.clock.pending()).toBe(SILENCE_TIMER);
    expect(phases(harness.service)).toEqual({});
  });
});
