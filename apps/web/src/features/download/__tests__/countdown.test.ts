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
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const WAIT_MS = 45_000;
const HALF_SECOND_MS = 500;
const SECOND_MS = 1_000;
const REFRESH_MS = 300;
const TWO_SECONDS_MS = 2_000;
const FIVE_SECONDS_MS = 5_000;
const TWENTY_SECONDS_MS = 20_000;
const HOUR_MS = 3_600_000;
const SILENCE_TIMER = 1;
const NO_TIMER = 0;
const LIVE: OpenStep = { kind: 'live' };
const OVER_WORDS = 'This song was tried a moment ago. You can retry now.';

type Move = 'advance' | 'sleep' | 'setBack';

function words({ service }: Connected, wanted = 'track-1'): string | null {
  const { items, now } = service.getState();
  const error = items.find(({ trackId }) => trackId === wanted)?.error;
  if (error?.kind !== 'download' || error.refusal === null) return null;
  return refusalText(error.refusal, now);
}

function secondsShown(harness: Connected): number {
  return Number.parseInt(words(harness)?.split('Retry in ')[1] ?? '0', 10);
}

function cooling(wait: string): string {
  return `This song was tried a moment ago. Retry in ${wait}.`;
}

function limited(wait: string): string {
  return `Too many retries just now. Retry in ${wait}.`;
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
  expect(words(harness)).toContain('45 seconds');
  return harness;
}

describe('a wait that the server asks for before the next retry', () => {
  it('is counted down from the moment it ends, also in a tab that slept', async () => {
    const harness = await waiting();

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

  it('is told to the screen once a second until it is over', async () => {
    const harness = await waiting();
    const heard: (string | null)[] = [];
    harness.service.subscribe(() => heard.push(words(harness)));

    harness.clock.advance(SECOND_MS - 1);
    expect(heard).toEqual([]);
    harness.clock.advance(1);
    expect(heard).toEqual([expect.stringContaining('44 seconds')]);
    harness.clock.advance(WAIT_MS - SECOND_MS);
    expect(heard).toHaveLength(WAIT_MS / SECOND_MS);
    expect(heard.at(-1)).toBe(OVER_WORDS);

    harness.clock.advance(TWO_SECONDS_MS);

    expect(heard).toHaveLength(WAIT_MS / SECOND_MS);
  });

  it('never counts up and always ends, however time passes, the tab sleeps or the clock is set back', async () => {
    const step = fc.record({
      move: fc.constantFrom<Move[]>('advance', 'sleep', 'setBack'),
      ms: fc.integer({ min: 0, max: TWO_SECONDS_MS }),
    });
    await fc.assert(
      fc.asyncProperty(fc.array(step, { maxLength: 5 }), async (steps) => {
        const harness = await waiting();
        let shown = secondsShown(harness);

        for (const { move, ms } of steps) {
          harness.clock[move](move === 'setBack' ? ms * HOUR_MS : ms);
          harness.clock.advance(0);
          expect(secondsShown(harness)).toBeLessThanOrEqual(shown);
          shown = secondsShown(harness);
        }
        harness.clock.advance(WAIT_MS + SECOND_MS);

        expect(words(harness)).toBe(OVER_WORDS);
      }),
    );
  });

  it('goes on when the clock of the computer is set back', async () => {
    const harness = await waiting();
    harness.clock.advance(TWENTY_SECONDS_MS);
    expect(words(harness)).toContain('25 seconds');

    harness.clock.setBack(HOUR_MS);
    harness.clock.advance(FIVE_SECONDS_MS);

    expect(words(harness)).toContain('21 seconds');
  });

  it('is counted beside the wait of another song, each to its own end', async () => {
    const harness = connected(
      [
        { kind: 'refused', refusal: { kind: 'cooling-down', waitMs: 3_000 } },
        { kind: 'refused', refusal: { kind: 'rate-limited', waitMs: 4_500 } },
      ],
      LIVE,
    );
    const second = { track_id: 'track-2', reason: 'no_match_found' };
    const running = { track_id: 'track-3', title: 'Third', artist: 'Ada Artist' };
    await harness.receive(
      acquisitionStartedFrameFactory.build({ data: running }),
      acquisitionFailedFrameFactory.build(),
      acquisitionFailedFrameFactory.build({ data: second }),
    );
    await harness.service.retry('track-1');
    await harness.service.retry('track-2');

    const eachHalfSecond = [
      [cooling('3 seconds'), limited('5 seconds')],
      [cooling('3 seconds'), limited('4 seconds')],
      [cooling('2 seconds'), limited('4 seconds')],
      [cooling('2 seconds'), limited('3 seconds')],
      [cooling('1 second'), limited('3 seconds')],
      [cooling('1 second'), limited('2 seconds')],
      [OVER_WORDS, limited('2 seconds')],
      [OVER_WORDS, limited('1 second')],
      [OVER_WORDS, limited('1 second')],
      [OVER_WORDS, 'There were too many retries. You can retry now.'],
    ];
    const seen = eachHalfSecond.map(() => {
      const both = [words(harness, 'track-1'), words(harness, 'track-2')];
      harness.clock.advance(HALF_SECOND_MS);
      return both;
    });

    expect(seen).toEqual(eachHalfSecond);
  });

  it('keeps its row for all of the wait and after it, with nothing else in the list', async () => {
    const harness = connected([
      { kind: 'refused', refusal: { kind: 'cooling-down', waitMs: WAIT_MS } },
    ]);
    await harness.receive(acquisitionFailedFrameFactory.build());
    await harness.service.retry('track-1');

    harness.clock.advance(WAIT_MS - SECOND_MS);
    expect(words(harness)).toBe(cooling('1 second'));
    harness.clock.advance(TWENTY_SECONDS_MS);

    expect(words(harness)).toBe(OVER_WORDS);
  });

  it.each([
    ['its song is retried', (harness: Connected) => harness.service.retry('track-1')],
    [
      'its song is dismissed',
      (harness: Connected) => {
        harness.service.dismiss('track-1');
      },
    ],
    [
      'the failed songs are cleared',
      (harness: Connected) => {
        harness.service.clearFailed();
      },
    ],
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
