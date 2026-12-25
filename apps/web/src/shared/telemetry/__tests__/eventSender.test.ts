import { createApiClient } from '@shared/apiClient';
import { ApiError, HTTP_UNAUTHORIZED, NetworkFailure } from '@shared/failure';
import { createHttpEventSender, EVENT_TYPES } from '@shared/telemetry';
import {
  fieldsAt,
  flagAt,
  load,
  namedCases,
  textAt,
  textsAt,
} from '@shared/telemetry/__tests__/sharedCases';
import { emptyReply, jsonReply, scriptedFetch, stalledBodyReply } from '@testing/scriptedFetch';
import { RESULTS_SHOWN_EVENT, SCREEN_VIEW_EVENT } from '@testing/telemetryFakes';
import { afterEach, describe, expect, it, vi } from 'vitest';

const ORIGIN = 'https://api.example.test';
const SERVER_ERROR = 503;
const TOO_MANY = 429;
const API_TIMEOUT_MS = 15_000;
const SIGNED_OUT_EVENT = {
  type: 'signin_submitted',
  event_id: 'e-3',
  client_occurred_at: '2026-12-10T08:00:02.000Z',
  correlation_id: 'journey-1',
} as const;

function senderOf(replies: Parameters<typeof scriptedFetch>[0], token: string | null = 'tok') {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: ORIGIN },
    {
      fetch: script.fetch,
      accessToken: () => Promise.resolve(token),
      newCorrelationId: () => 'minted-1',
    },
  );
  const sender = createHttpEventSender({ client, appVersion: 'abc1234' });
  return { script, sender };
}

afterEach(() => {
  vi.useRealTimers();
});

describe('the event sender', () => {
  it('settles within the deadline when a refused reply stalls, so the outbox can go on', async () => {
    vi.useFakeTimers();
    const { sender } = senderOf([stalledBodyReply(SERVER_ERROR)]);
    const settled = vi.fn();
    sender.send(SCREEN_VIEW_EVENT, 'signed_in').catch(settled);

    await vi.advanceTimersByTimeAsync(API_TIMEOUT_MS);

    expect(settled).toHaveBeenCalledWith(expect.objectContaining({ status: SERVER_ERROR }));
  });

  it('posts a screen view to the telemetry path with the bearer token', async () => {
    const { script, sender } = senderOf([emptyReply()]);
    await sender.send(SCREEN_VIEW_EVENT, 'signed_in');
    expect(script.requests).toHaveLength(1);
    expect(script.requests[0]).toMatchObject({
      url: `${ORIGIN}/v1/telemetry/events`,
      method: 'POST',
      headers: { authorization: 'Bearer tok', 'content-type': 'application/json' },
      body: SCREEN_VIEW_EVENT,
    });
  });

  it('carries a correlation id on a signed-in and on an open event', async () => {
    const { script, sender } = senderOf([emptyReply(), emptyReply()]);
    await sender.send(SCREEN_VIEW_EVENT, 'signed_in');
    await sender.send(SIGNED_OUT_EVENT, 'open');
    expect(script.requests.map((request) => request.headers['x-correlation-id'])).toEqual([
      'minted-1',
      'minted-1',
    ]);
  });

  it('keeps the request alive past the page hiding', async () => {
    const { script, sender } = senderOf([emptyReply()]);
    await sender.send(SCREEN_VIEW_EVENT, 'signed_in');
    expect(script.requests[0]?.keepalive).toBe(true);
  });

  it('reads the error code from a refused reply', async () => {
    const { sender } = senderOf([
      jsonReply(TOO_MANY, { detail: 'slow down', code: 'rate_limited' }),
    ]);
    const failure = await sender
      .send(SCREEN_VIEW_EVENT, 'signed_in')
      .catch((error: unknown) => error);
    expect(failure).toMatchObject({ status: TOO_MANY, code: 'rate_limited' });
  });

  it('posts an impression to the search events path', async () => {
    const { script, sender } = senderOf([emptyReply()]);
    await sender.send(RESULTS_SHOWN_EVENT, 'signed_in');
    expect(script.requests[0]?.url).toBe(`${ORIGIN}/v1/search/events`);
  });

  it('throws the refusal with its status', async () => {
    const { sender } = senderOf([jsonReply(SERVER_ERROR, { detail: 'down' })]);
    const failure = await sender
      .send(SCREEN_VIEW_EVENT, 'signed_in')
      .catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(ApiError);
    expect(failure).toMatchObject({ status: SERVER_ERROR });
  });

  it('throws a network failure when nothing answers', async () => {
    const { sender } = senderOf([new Error('offline')]);
    await expect(sender.send(SCREEN_VIEW_EVENT, 'signed_in')).rejects.toBeInstanceOf(
      NetworkFailure,
    );
  });

  it('throws unauthorized without asking the server when no one is signed in', async () => {
    const { script, sender } = senderOf([], null);
    const failure = await sender
      .send(SCREEN_VIEW_EVENT, 'signed_in')
      .catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(ApiError);
    expect(failure).toMatchObject({ status: HTTP_UNAUTHORIZED });
    expect(script.requests).toEqual([]);
  });
});

describe('the event sender for an event with no session', () => {
  it('posts to the public path with no token, even when someone is signed in', async () => {
    const { script, sender } = senderOf([emptyReply()]);
    await sender.send(SIGNED_OUT_EVENT, 'open');
    expect(script.requests[0]).toMatchObject({
      url: `${ORIGIN}${textAt(fieldsAt(load('events.json'), 'paths'), 'open')}`,
      method: 'POST',
      body: SIGNED_OUT_EVENT,
    });
    expect(script.requests[0]?.headers.authorization).toBeUndefined();
  });

  it('names its platform and build in the headers the public route requires', async () => {
    const { script, sender } = senderOf([emptyReply()]);
    await sender.send(SIGNED_OUT_EVENT, 'open');
    const names = textsAt(load('events.json'), 'openHeaders');
    expect(names.length).toBeGreaterThan(0);
    for (const name of names) {
      expect(script.requests[0]?.headers[name.toLowerCase()]).toBeTruthy();
    }
    expect(script.requests[0]?.headers['x-altune-platform']).toBe('web');
    expect(script.requests[0]?.headers['x-altune-app-version']).toBe('abc1234');
  });

  it('sends with no token when none exists', async () => {
    const { script, sender } = senderOf([emptyReply()], null);
    await sender.send(SIGNED_OUT_EVENT, 'open');
    expect(script.requests).toHaveLength(1);
  });

  it('throws the refusal with its status, so the outbox can retry a 429', async () => {
    const { sender } = senderOf([jsonReply(TOO_MANY, { detail: 'slow down' })]);
    const failure = await sender.send(SIGNED_OUT_EVENT, 'open').catch((error: unknown) => error);
    expect(failure).toMatchObject({ status: TOO_MANY });
  });
});

describe('the path of an event: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'pathOf'))('%s', async (_name, row) => {
    const { script, sender } = senderOf([emptyReply()]);
    const type = EVENT_TYPES.find((candidate) => candidate === textAt(row, 'type'));
    if (type === undefined) throw new Error(`unknown event type ${textAt(row, 'type')}`);
    await sender.send({ ...SCREEN_VIEW_EVENT, type }, flagAt(row, 'open') ? 'open' : 'signed_in');
    expect(script.requests[0]?.url).toBe(`${ORIGIN}${textAt(row, 'expect')}`);
  });
});
