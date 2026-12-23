import type { Connected } from '@features/download/__tests__/connectedDownloads';
import { connected, pass, phases } from '@features/download/__tests__/connectedDownloads';
import type { OpenStep } from '@testing/downloadFakes';
import {
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
} from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const REFRESH_MS = 300;
const ONE_CALL = 1;
const NO_CALLS = 0;
const LOST: OpenStep = { kind: 'throws', error: new Error('network down') };

describe('a screen that breaks when it is told of a change', () => {
  const TITLE = 'A Private Song';
  const NOTICE_AFTER_MS = 3_000;

  interface Broken {
    times: number;
  }

  function breakAlways({ service }: Connected): Broken {
    const broke: Broken = { times: 0 };
    service.subscribe(() => {
      broke.times += 1;
      throw new TypeError(`cannot draw ${TITLE}`);
    });
    return broke;
  }

  it('does not keep the retry of a song from being sent', async () => {
    const harness = connected([{ kind: 'started' }]);
    await harness.receive(acquisitionFailedFrameFactory.build());
    const broke = breakAlways(harness);

    expect(await harness.service.retry('track-1')).toEqual({ kind: 'started' });
    expect(broke.times).toBeGreaterThan(NO_CALLS);
  });

  it('does not keep the library from being reloaded once the retry is accepted', async () => {
    const harness = connected([{ kind: 'started' }]);
    await harness.receive(acquisitionFailedFrameFactory.build());
    await pass(harness, REFRESH_MS);
    harness.refreshes.count = 0;
    const leave = harness.service.subscribe(() => {
      if (phases(harness.service)['track-1'] !== 'finding') return;
      leave();
      throw new Error('the screen broke');
    });

    await harness.service.retry('track-1');
    await pass(harness, REFRESH_MS);

    expect(harness.warnings).toHaveLength(ONE_CALL);
    expect(harness.refreshes.count).toBe(ONE_CALL);
  });

  it('leaves nothing of the account that signs out, and logs nothing', async () => {
    const harness = connected([], LOST, { kind: 'live' });
    await harness.receive(acquisitionStartedFrameFactory.build());
    harness.wire.streams[0]?.end();
    await flushPromises();
    harness.clock.advance(NOTICE_AFTER_MS);
    expect(harness.service.getState().interrupted).toBe(true);
    harness.warnings.length = 0;
    const broke = breakAlways(harness);

    expect(harness.stop).not.toThrow();
    expect(broke.times).toBeGreaterThan(NO_CALLS);

    expect(harness.service.getState()).toEqual({
      items: [],
      interrupted: false,
      now: NOTICE_AFTER_MS,
    });
    expect(harness.clock.pending()).toBe(NO_CALLS);
    expect(harness.warnings).toEqual([]);
  });

  it('does not keep the next account from its own stream', async () => {
    const harness = connected([], { kind: 'live' });
    await harness.receive(acquisitionStartedFrameFactory.build());
    const broke = breakAlways(harness);
    harness.stop();
    expect(broke.times).toBeGreaterThan(NO_CALLS);
    expect(phases(harness.service)).toEqual({});

    harness.service.connect();
    await harness.receive(acquisitionProgressFrameFactory.build());

    expect(phases(harness.service)).toEqual({ 'track-1': 'downloading' });
  });

  it('is logged for the next account again, once that account hears of a change', async () => {
    const harness = connected([], { kind: 'live' });
    await harness.receive(acquisitionStartedFrameFactory.build());
    const broke = breakAlways(harness);
    harness.stop();
    expect(broke.times).toBeGreaterThan(NO_CALLS);
    expect(harness.warnings).toHaveLength(NO_CALLS);

    harness.service.connect();
    await harness.receive(acquisitionStartedFrameFactory.build());

    expect(harness.warnings).toHaveLength(ONE_CALL);
  });

  it('does not keep another screen from being told', async () => {
    const harness = connected();
    const broke = breakAlways(harness);
    const heard: Record<string, string>[] = [];
    harness.service.subscribe(() => heard.push(phases(harness.service)));

    await harness.receive(acquisitionStartedFrameFactory.build());

    expect(broke.times).toBeGreaterThan(NO_CALLS);
    expect(heard).toEqual([{ 'track-1': 'finding' }]);
  });

  it('is named in the log by the kind of its error, with none of its words', async () => {
    const harness = connected();
    breakAlways(harness);

    await harness.receive(
      acquisitionStartedFrameFactory.build({
        data: { track_id: 'track-1', title: TITLE, artist: 'Ada Artist' },
      }),
    );

    expect(harness.logged).toEqual([
      {
        message: '[download] a screen broke when it was told of a change (TypeError)',
        details: [],
      },
    ]);
  });
});
