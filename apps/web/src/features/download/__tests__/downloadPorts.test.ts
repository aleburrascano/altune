import { createHttpAcquisitionPort, createHttpStreamOpener } from '@features/download';
import type { ListedTrack } from '@features/download/core/lifecycle';
import type { AcquisitionPort, StreamOpener } from '@features/download/ports/downloadPorts';
import type { ApiClient } from '@shared/apiClient';
import { createApiClient } from '@shared/apiClient';
import { isAbort, NetworkFailure } from '@shared/failure';
import type { Scheduler } from '@shared/lifetime';
import { startLifetime } from '@shared/lifetime';
import type { FakeAcquisition } from '@testing/downloadFakes';
import { fakeAcquisition, fakeOpener, fakeScheduler, MISSING_TRACK } from '@testing/downloadFakes';
import { problemFactory, runningDownloadFactory, trackStatusFactory } from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import {
  acceptedReply,
  jsonReply,
  scriptedFetch,
  silentReply,
  stalledBodyReply,
} from '@testing/scriptedFetch';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const OK = 200;
const NOT_FOUND = 404;
const CONFLICT = 409;
const SERVER_ERROR = 500;
const UNAVAILABLE = 503;
const WAIT_MS = 1_000;
const SEVEN_SECONDS_MS = 7_000;

function clientOver(reply: ScriptedReply): ApiClient {
  return createApiClient(
    { baseUrl: 'https://altune.test' },
    {
      fetch: scriptedFetch([reply]).fetch,
      accessToken: () => Promise.resolve('access-1'),
      newCorrelationId: () => 'corr-1',
    },
  );
}

type Ending = 'ends' | 'breaks';
type Delivery = (parts: readonly string[], ending: Ending) => StreamOpener;

interface OpenerSubject {
  readonly name: string;
  readonly delivers: Delivery;
  readonly goesQuiet: () => StreamOpener;
  readonly neverAnswers: () => StreamOpener;
  readonly refuses: () => StreamOpener;
  readonly isUnreachable: () => StreamOpener;
}

function fakeDelivery(parts: readonly string[], ending: Ending): StreamOpener {
  const fake = fakeOpener({ kind: 'live' });
  return {
    open: async (request) => {
      const opening = await fake.opener.open(request);
      const [stream] = fake.streams;
      for (const part of parts) stream?.push(part);
      if (ending === 'ends') stream?.end();
      else stream?.fail(new NetworkFailure('unreachable', 'connection reset'));
      return opening;
    },
  };
}

function bodyOf(parts: readonly string[], ending: Ending): Response {
  const unread = parts.map((part) => new TextEncoder().encode(part));
  const body = new ReadableStream<Uint8Array>({
    pull: (controller) => {
      const next = unread.shift();
      if (next !== undefined) controller.enqueue(next);
      else if (ending === 'ends') controller.close();
      else controller.error(new TypeError('connection reset'));
    },
  });
  return new Response(body, { status: OK });
}

function httpOpener(reply: ScriptedReply): StreamOpener {
  return createHttpStreamOpener({
    client: clientOver(reply),
    log: { warn: () => undefined },
  });
}

const OPENERS: readonly OpenerSubject[] = [
  {
    name: 'fakeOpener',
    delivers: fakeDelivery,
    goesQuiet: () => fakeOpener({ kind: 'live' }).opener,
    neverAnswers: () => fakeOpener({ kind: 'hangs' }).opener,
    refuses: () =>
      fakeOpener({ kind: 'refused', status: UNAVAILABLE, waitMs: SEVEN_SECONDS_MS }).opener,
    isUnreachable: () =>
      fakeOpener({ kind: 'throws', error: new NetworkFailure('unreachable', 'no network') }).opener,
  },
  {
    name: 'createHttpStreamOpener',
    delivers: (parts, ending) => httpOpener(bodyOf(parts, ending)),
    goesQuiet: () => httpOpener(stalledBodyReply(OK)),
    neverAnswers: () => httpOpener(silentReply()),
    refuses: () =>
      httpOpener(new Response('busy', { status: UNAVAILABLE, headers: { 'Retry-After': '7' } })),
    isUnreachable: () => httpOpener(new TypeError('Failed to fetch')),
  },
];

interface Heard {
  readonly text: string;
  readonly error: unknown;
}

async function heardFrom(opener: StreamOpener, signal: AbortSignal): Promise<Heard> {
  let text = '';
  try {
    const opening = await opener.open({ lastEventId: '', signal });
    if (opening.kind === 'refused') return { text: 'refused', error: null };
    for await (const chunk of opening.chunks) text += chunk;
    return { text, error: null };
  } catch (error) {
    return { text, error };
  }
}

describe.each(OPENERS)('a stream opener: $name', (subject) => {
  it('hands over the text in order and ends when the server does', async () => {
    const opener = subject.delivers(['one ', 'two'], 'ends');

    const heard = await heardFrom(opener, new AbortController().signal);

    expect(heard).toEqual({ text: 'one two', error: null });
  });

  it('hands over what came before a break, then rejects with a network failure', async () => {
    const opener = subject.delivers(['one '], 'breaks');

    const heard = await heardFrom(opener, new AbortController().signal);

    expect(heard.text).toBe('one ');
    expect(heard.error).toBeInstanceOf(NetworkFailure);
  });

  it.each([
    ['while the stream is quiet', subject.goesQuiet],
    ['before the server answers', subject.neverAnswers],
  ])('rejects with an abort when the caller leaves %s', async (_when, open) => {
    const leaving = new AbortController();
    const heard = heardFrom(open(), leaving.signal);

    leaving.abort();

    expect(isAbort((await heard).error)).toBe(true);
  });

  it('answers a refusal with its error and the wait in ms, and does not throw', async () => {
    const { signal } = new AbortController();

    const opening = await subject.refuses().open({ lastEventId: '', signal });

    expect(opening).toMatchObject({
      kind: 'refused',
      error: { status: UNAVAILABLE, waitMs: SEVEN_SECONDS_MS },
    });
  });

  it('rejects with a network failure when the server cannot be reached', async () => {
    const heard = await heardFrom(subject.isUnreachable(), new AbortController().signal);

    expect(heard.error).toBeInstanceOf(NetworkFailure);
  });
});

interface AcquisitionSubject {
  readonly name: string;
  readonly grants: () => AcquisitionPort;
  readonly refuses: () => AcquisitionPort;
  readonly reportsFailed: () => AcquisitionPort;
  readonly knowsNoTrack: () => AcquisitionPort;
  readonly breaks: () => AcquisitionPort;
  readonly runsOne: () => AcquisitionPort;
}

function fakeRunning(track: ListedTrack): AcquisitionPort {
  const fake = fakeAcquisition();
  fake.lists.push([track]);
  return fake.port;
}

function fakeReporting(report: FakeAcquisition['reports'][number]): AcquisitionPort {
  const fake = fakeAcquisition();
  fake.reports.push(report);
  return fake.port;
}

function httpAcquisition(reply: ScriptedReply): AcquisitionPort {
  return createHttpAcquisitionPort({
    client: clientOver(reply),
    log: { warn: () => undefined },
  });
}

type Problem = ReturnType<typeof problemFactory.build>;

function problemReply(status: number, code: Problem['code']): ScriptedReply {
  return jsonReply(status, problemFactory.build({ status, code }));
}

const FAILED_STATUS = trackStatusFactory.build({
  acquisition_status: 'failed',
  failure_reason: 'storage_failed: disk full',
});

const ACQUISITIONS: readonly AcquisitionSubject[] = [
  {
    name: 'fakeAcquisition',
    grants: () => fakeAcquisition({ kind: 'started' }).port,
    refuses: () => fakeAcquisition({ kind: 'refused', refusal: 'already-running' }).port,
    reportsFailed: () =>
      fakeReporting({ status: 'failed', reason: 'storage_failed', attempt: null, facts: null }),
    knowsNoTrack: () => fakeReporting(MISSING_TRACK),
    breaks: () => fakeReporting(new Error('status down')),
    runsOne: () =>
      fakeRunning({
        trackId: 'track-1',
        phase: 'downloading',
        names: { title: 'First Light', artist: 'Ada Artist' },
      }),
  },
  {
    name: 'createHttpAcquisitionPort',
    grants: () => httpAcquisition(acceptedReply()),
    refuses: () => httpAcquisition(problemReply(CONFLICT, 'acquisition.job_in_flight')),
    reportsFailed: () => httpAcquisition(jsonReply(OK, FAILED_STATUS)),
    knowsNoTrack: () => httpAcquisition(problemReply(NOT_FOUND, 'catalog.track_not_found')),
    breaks: () => httpAcquisition(problemReply(SERVER_ERROR, 'internal')),
    runsOne: () =>
      httpAcquisition(
        jsonReply(OK, { items: [runningDownloadFactory.build()], has_more: false, total: 1 }),
      ),
  },
];

describe.each(ACQUISITIONS)('an acquisition port: $name', (subject) => {
  it('answers started when the server accepts a retry', async () => {
    expect(await subject.grants().retry('track-1', () => false)).toEqual({ kind: 'started' });
  });

  it('answers a refused retry with its reason, and does not throw', async () => {
    expect(await subject.refuses().retry('track-1', () => false)).toEqual({
      kind: 'refused',
      refusal: 'already-running',
    });
  });

  it('reports a failed track with its reason', async () => {
    expect(await subject.reportsFailed().status('track-1', () => false)).toMatchObject({
      status: 'failed',
      reason: 'storage_failed',
    });
  });

  it('answers missing for a track the server no longer knows, and does not throw', async () => {
    expect(await subject.knowsNoTrack().status('track-1', () => false)).toEqual({
      status: 'missing',
    });
  });

  it('lists the songs that run, each with its names and its step', async () => {
    expect(await subject.runsOne().running()).toEqual({
      tracks: [
        {
          trackId: 'track-1',
          phase: 'downloading',
          names: { title: 'First Light', artist: 'Ada Artist' },
        },
      ],
      hasMore: false,
      total: 1,
    });
  });

  it('rejects when the status cannot be read', async () => {
    await expect(subject.breaks().status('track-1', () => false)).rejects.toBeInstanceOf(Error);
  });
});

interface Clock {
  readonly scheduler?: Scheduler;
  readonly advance: (ms: number) => void;
}

interface ClockSubject {
  readonly name: string;
  readonly create: () => Clock;
}

const CLOCKS: readonly ClockSubject[] = [
  { name: 'fakeScheduler', create: fakeScheduler },
  {
    name: 'the timers of the browser',
    create: () => ({
      advance: (ms) => {
        vi.advanceTimersByTime(ms);
      },
    }),
  },
];

describe.each(CLOCKS)('a lifetime on $name', ({ create }) => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it('runs once, when the wait is over and not before', () => {
    const { scheduler, advance } = create();
    const ran: string[] = [];
    startLifetime(scheduler).after('wait', WAIT_MS, () => ran.push('ran'));

    advance(WAIT_MS - 1);
    expect(ran).toEqual([]);
    advance(1);
    expect(ran).toEqual(['ran']);
    advance(WAIT_MS);

    expect(ran).toEqual(['ran']);
  });

  it('never runs what was stopped, and runs the rest in time order', () => {
    const { scheduler, advance } = create();
    const life = startLifetime(scheduler);
    const ran: string[] = [];
    life.after('late', WAIT_MS + WAIT_MS, () => ran.push('late'));
    life.after('stopped', WAIT_MS, () => ran.push('stopped'));
    life.after('early', WAIT_MS, () => ran.push('early'));

    life.stop('stopped');
    advance(WAIT_MS + WAIT_MS);

    expect(ran).toEqual(['early', 'late']);
  });
});
