import type { Connected } from '@features/download/__tests__/connectedDownloads';
import { connected, pass, phases } from '@features/download/__tests__/connectedDownloads';
import type { OpenStep } from '@testing/downloadFakes';
import { sseText } from '@testing/downloadFakes';
import { acquisitionFailedFrameFactory, acquisitionStartedFrameFactory } from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const LOST: OpenStep = { kind: 'throws', error: new Error('network down') };
const FIRST_RECONNECT_MS = 1_000;
const NOTICE_AFTER_MS = 3_000;
const FIRST_AND_SECOND = 2;
const NO_CALLS = 0;

describe('signing out while a change is being shown', () => {
  const UNREADABLE = 'event: x\ndata: {"a\n\n';

  function leaveAt(harness: Connected, phase: string | undefined, then?: Error): void {
    const leave = harness.service.subscribe(() => {
      if (phases(harness.service)['track-1'] !== phase) return;
      leave();
      harness.stop();
      if (then !== undefined) throw then;
    });
  }

  function expectNothingLeft({ service, clock, script, warnings }: Connected): void {
    expect(service.getState().items).toEqual([]);
    expect(clock.pending()).toBe(NO_CALLS);
    expect(script.statusAsked).toEqual([]);
    expect(warnings).toEqual([]);
  }

  it('reads no further update of the same chunk', async () => {
    const harness = connected();
    await flushPromises();
    leaveAt(harness, 'finding');
    const second = { track_id: 'track-2', title: 'Second', artist: 'Ada Artist' };
    const updates = [
      acquisitionStartedFrameFactory.build(),
      acquisitionStartedFrameFactory.build({ id: 'evt-8', data: second }),
    ];

    harness.wire.streams[0]?.push(updates.map(sseText).join('') + UNREADABLE);
    await flushPromises();

    expectNothingLeft(harness);
    expect(harness.recorded.events).toEqual([]);
  });

  it('counts and logs no lost update when the screen breaks as it leaves', async () => {
    const harness = connected();
    leaveAt(harness, 'finding', new Error('the screen broke'));

    await harness.receive(acquisitionStartedFrameFactory.build());

    expectNothingLeft(harness);
  });

  it('counts no lost events when the stream is back and the notice goes', async () => {
    const harness = connected([], LOST, { kind: 'live' });
    await harness.receive(acquisitionStartedFrameFactory.build({ id: '' }));
    harness.wire.streams[0]?.end();
    await flushPromises();
    await pass(harness, FIRST_RECONNECT_MS);
    await pass(harness, NOTICE_AFTER_MS - FIRST_RECONNECT_MS);
    harness.warnings.length = 0;
    leaveAt(harness, 'finding');

    harness.wire.streams.at(-1)?.push(': ping\n\n');
    await flushPromises();

    expect(harness.wire.streams).toHaveLength(FIRST_AND_SECOND);
    expectNothingLeft(harness);
  });

  it('asks for no reload of the library when a retry is accepted', async () => {
    const harness = connected([{ kind: 'started' }]);
    await harness.receive(acquisitionFailedFrameFactory.build());
    harness.script.statusAsked.length = 0;
    leaveAt(harness, 'finding');

    await harness.service.retry('track-1');

    expectNothingLeft(harness);
  });
});
