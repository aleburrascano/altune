import { createDownloadsService, createHttpAcquisitionPort } from '@features/download';
import type { Connected } from '@features/download/__tests__/connectedDownloads';
import {
  connected,
  pass,
  phases,
  READY_REPORT,
} from '@features/download/__tests__/connectedDownloads';
import { createApiClient } from '@shared/apiClient';
import type { OpenStep, WireFrame } from '@testing/downloadFakes';
import { fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import {
  acquisitionFailedFrameFactory,
  acquisitionStartedFrameFactory,
  problemFactory,
  resyncFrameFactory,
  trackStatusFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { describe, expect, it } from 'vitest';

const LOST: OpenStep = { kind: 'throws', error: new Error('network down') };
const FIRST_RECONNECT_MS = 1_000;
const NOTICE_AFTER_MS = 3_000;
const FIRST_AND_SECOND = 2;
const NO_CALLS = 0;
const OK = 200;
const UNAVAILABLE = 503;
const LIST_URL = 'https://altune.test/v1/downloads';
const STATUS_URL = 'https://altune.test/v1/tracks/track-1/status';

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

  it('logs nothing when an answer makes the screen leave and break', async () => {
    const harness = connected();
    await harness.receive(acquisitionStartedFrameFactory.build());
    harness.script.reports.push(READY_REPORT);
    leaveAt(harness, 'finishing', new Error('the screen broke'));

    await harness.receive(resyncFrameFactory.build());

    expect(harness.script.statusAsked).toEqual(['track-1']);
    expect(harness.service.getState().items).toEqual([]);
    expect(harness.warnings).toEqual([]);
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

describe('a reply that comes after sign-out', () => {
  function overHttp(reply: Promise<Response>) {
    const wire = fakeOpener({ kind: 'live' });
    const nothingRuns = jsonReply(OK, { items: [], has_more: false });
    const server = scriptedFetch([nothingRuns, () => reply]);
    const warnings: string[] = [];
    const log = { warn: (message: string) => warnings.push(message) };
    const client = createApiClient(
      { baseUrl: 'https://altune.test' },
      {
        fetch: server.fetch,
        accessToken: () => Promise.resolve('access-1'),
        newCorrelationId: () => 'corr-1',
      },
    );
    const service = createDownloadsService({
      opener: wire.opener,
      acquisition: createHttpAcquisitionPort({ client, log }),
      scheduler: fakeScheduler().scheduler,
      now: () => 0,
      telemetry: recordingTelemetry().telemetry,
      log,
      random: () => 0,
      onLibraryFrame: () => false,
      onLibraryChanged: () => undefined,
    });
    async function receive(frame: WireFrame): Promise<void> {
      await flushPromises();
      wire.streams[0]?.push(sseText(frame));
      await flushPromises();
    }
    return { service, stop: service.connect(), receive, warnings, requests: server.requests };
  }

  it('is not logged when it holds a status that the app does not know', async () => {
    const reply = deferred<Response>();
    const { stop, receive, warnings, requests } = overHttp(reply.promise);
    await receive(acquisitionStartedFrameFactory.build());
    await receive(resyncFrameFactory.build());
    expect(requests.map(({ url }) => url)).toEqual([LIST_URL, STATUS_URL]);

    stop();
    reply.resolve(jsonReply(OK, { ...trackStatusFactory.build(), acquisition_status: 'paused' }));
    await flushPromises();

    expect(warnings).toEqual([]);
  });

  it('is not logged when it refuses a retry, and the caller still gets the refusal', async () => {
    const reply = deferred<Response>();
    const { service, stop, receive, warnings } = overHttp(reply.promise);
    await receive(acquisitionStartedFrameFactory.build());
    const sent = service.retry('track-1');

    stop();
    const paused = problemFactory.build({ status: UNAVAILABLE, code: 'download.paused' });
    reply.resolve(jsonReply(UNAVAILABLE, paused));

    expect(await sent).toEqual({ kind: 'refused', refusal: 'paused' });
    expect(warnings).toEqual([]);
  });
});
