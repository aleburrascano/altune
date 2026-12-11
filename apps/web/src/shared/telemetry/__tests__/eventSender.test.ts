import { ApiError, HTTP_UNAUTHORIZED, NetworkFailure } from '@shared/failure';
import { createHttpEventSender } from '@shared/telemetry';
import { emptyReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { RESULTS_SHOWN_EVENT, SCREEN_VIEW_EVENT } from '@testing/telemetryFakes';
import { describe, expect, it } from 'vitest';

const ORIGIN = 'https://api.example.test';
const SERVER_ERROR = 503;

function senderOf(replies: Parameters<typeof scriptedFetch>[0], token: string | null = 'tok') {
  const script = scriptedFetch(replies);
  const sender = createHttpEventSender({
    origin: ORIGIN,
    fetch: script.fetch,
    accessToken: () => Promise.resolve(token),
  });
  return { script, sender };
}

describe('the event sender', () => {
  it('posts a screen view to the telemetry path with the bearer token', async () => {
    const { script, sender } = senderOf([emptyReply()]);
    await sender.send(SCREEN_VIEW_EVENT);
    expect(script.requests).toHaveLength(1);
    expect(script.requests[0]).toMatchObject({
      url: `${ORIGIN}/v1/telemetry/events`,
      method: 'POST',
      headers: { authorization: 'Bearer tok', 'content-type': 'application/json' },
      body: SCREEN_VIEW_EVENT,
    });
  });

  it('posts an impression to the discovery path', async () => {
    const { script, sender } = senderOf([emptyReply()]);
    await sender.send(RESULTS_SHOWN_EVENT);
    expect(script.requests[0]?.url).toBe(`${ORIGIN}/v1/discovery/events`);
  });

  it('throws the refusal with its status', async () => {
    const { sender } = senderOf([jsonReply(SERVER_ERROR, { detail: 'down' })]);
    const failure = await sender.send(SCREEN_VIEW_EVENT).catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(ApiError);
    expect(failure).toMatchObject({ status: SERVER_ERROR });
  });

  it('throws a network failure when nothing answers', async () => {
    const { sender } = senderOf([new Error('offline')]);
    await expect(sender.send(SCREEN_VIEW_EVENT)).rejects.toBeInstanceOf(NetworkFailure);
  });

  it('throws unauthorized without asking the server when no one is signed in', async () => {
    const { script, sender } = senderOf([], null);
    const failure = await sender.send(SCREEN_VIEW_EVENT).catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(ApiError);
    expect(failure).toMatchObject({ status: HTTP_UNAUTHORIZED });
    expect(script.requests).toEqual([]);
  });
});
