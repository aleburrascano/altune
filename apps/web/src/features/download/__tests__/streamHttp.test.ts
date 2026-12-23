import { createHttpStreamOpener } from '@features/download';
import type { StreamOpener } from '@features/download/ports/downloadPorts';
import { createApiClient } from '@shared/apiClient';
import { ContractError, isAbort, NetworkFailure } from '@shared/failure';
import { problemFactory } from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { scriptedFetch } from '@testing/scriptedFetch';
import { describe, expect, it } from 'vitest';

const ORIGIN = 'https://altune.test';
const URL_OF_EVENTS = `${ORIGIN}/v1/events`;
const OK = 200;
const UTF8_LEAD_BYTE = 195;
const UNAUTHORIZED = 401;
const TOO_MANY = 429;
const SEVEN_SECONDS_MS = 7_000;

function openerOver(replies: readonly ScriptedReply[], token: string | null = 'access-1') {
  const wire = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: ORIGIN },
    {
      fetch: wire.fetch,
      accessToken: () => Promise.resolve(token),
      newCorrelationId: () => 'minted-1',
    },
  );
  const logged: string[] = [];
  const opener: StreamOpener = createHttpStreamOpener({
    client,
    log: { warn: (message) => logged.push(message) },
    now: () => 0,
  });
  return { wire, opener, logged };
}

function bodyOf(parts: readonly Uint8Array[]): Response {
  const body = new ReadableStream<Uint8Array>({
    start: (controller) => {
      parts.forEach((part) => {
        controller.enqueue(part);
      });
      controller.close();
    },
  });
  return new Response(body, { status: OK });
}

async function collected(chunks: AsyncIterable<string>): Promise<string> {
  let text = '';
  for await (const chunk of chunks) text += chunk;
  return text;
}

describe('opening the stream of events over HTTP', () => {
  it('asks with the bearer token, a correlation id and the event-stream type, resuming from the last event id', async () => {
    const { wire, opener } = openerOver([bodyOf([])]);

    await opener.open({ lastEventId: 'evt-9', signal: new AbortController().signal });

    expect(wire.requests[0]?.url).toBe(URL_OF_EVENTS);
    expect(wire.requests[0]?.headers).toMatchObject({
      authorization: 'Bearer access-1',
      accept: 'text/event-stream',
      'last-event-id': 'evt-9',
      'x-correlation-id': 'minted-1',
    });
  });

  it('sends no Last-Event-ID on the first connection', async () => {
    const { wire, opener } = openerOver([bodyOf([])]);

    await opener.open({ lastEventId: '', signal: new AbortController().signal });

    expect(wire.requests).toHaveLength(1);
    expect(wire.requests[0]?.headers['last-event-id']).toBeUndefined();
  });

  it('decodes the body as text even when a character is split across reads', async () => {
    const bytes = new TextEncoder().encode('data: {"t":"é"}\n\n');
    const split = bytes.indexOf(UTF8_LEAD_BYTE) + 1;
    const { opener } = openerOver([bodyOf([bytes.slice(0, split), bytes.slice(split)])]);

    const opening = await opener.open({ lastEventId: '', signal: new AbortController().signal });

    expect(opening.kind).toBe('open');
    if (opening.kind === 'open') {
      expect(await collected(opening.chunks)).toBe('data: {"t":"é"}\n\n');
    }
  });

  it('is refused without a request when there is no signed-in token', async () => {
    const { wire, opener } = openerOver([], null);

    const opening = await opener.open({ lastEventId: '', signal: new AbortController().signal });

    expect(opening).toMatchObject({
      kind: 'refused',
      error: { status: UNAUTHORIZED },
      waitMs: 0,
    });
    expect(wire.requests).toEqual([]);
  });

  it('reports the status, the code, the correlation id and the wait in ms when the server refuses', async () => {
    const code = 'eventstream.too_many_streams';
    const problem = problemFactory.build({ status: TOO_MANY, code });
    const refusal = new Response(JSON.stringify(problem), {
      status: TOO_MANY,
      headers: { 'Retry-After': '7', 'X-Correlation-ID': 'corr-9' },
    });
    const { opener } = openerOver([refusal]);

    const opening = await opener.open({ lastEventId: '', signal: new AbortController().signal });

    expect(opening).toMatchObject({
      kind: 'refused',
      error: { status: TOO_MANY, code, correlationId: 'corr-9' },
      waitMs: SEVEN_SECONDS_MS,
    });
  });

  it('rejects with a network failure and its message when the network is down', async () => {
    const { opener } = openerOver([new TypeError('Failed to fetch')]);

    const failure = await opener
      .open({ lastEventId: '', signal: new AbortController().signal })
      .catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(NetworkFailure);
    expect(failure).toMatchObject({ message: 'Failed to fetch' });
  });

  it('rejects with an abort when the caller left before it asked', async () => {
    const leaving = new AbortController();
    leaving.abort();
    const { opener } = openerOver([new DOMException('aborted', 'AbortError')]);

    const failure = await opener
      .open({ lastEventId: '', signal: leaving.signal })
      .catch((error: unknown) => error);

    expect(isAbort(failure)).toBe(true);
  });

  it('rejects an answer with no body as a broken reply, not as a refusal', async () => {
    const { opener } = openerOver([new Response(null, { status: OK })]);

    const opening = opener.open({ lastEventId: '', signal: new AbortController().signal });

    await expect(opening).rejects.toBeInstanceOf(ContractError);
  });

  it('closes the reply when its reader leaves before the end', async () => {
    let isClosed = false;
    const endless = new ReadableStream<Uint8Array>({
      start: (controller) => {
        controller.enqueue(new TextEncoder().encode(': hello\n\n'));
      },
      cancel: () => {
        isClosed = true;
      },
    });
    const { opener } = openerOver([new Response(endless, { status: OK })]);
    const opening = await opener.open({ lastEventId: '', signal: new AbortController().signal });
    if (opening.kind !== 'open') throw new Error('the stream was refused');

    const heard: string[] = [];
    for await (const chunk of opening.chunks) {
      heard.push(chunk);
      break;
    }

    expect(heard).toEqual([': hello\n\n']);
    expect(isClosed).toBe(true);
  });

  it('logs nothing when closing the reply breaks for a reader that has left', async () => {
    let closes = 0;
    const leaving = new AbortController();
    const stuck = new ReadableStream<Uint8Array>({
      start: (controller) => {
        controller.enqueue(new TextEncoder().encode(': hello\n\n'));
      },
      cancel: () => {
        closes += 1;
        return Promise.reject(new TypeError('closing broke'));
      },
    });
    const { opener, logged } = openerOver([new Response(stuck, { status: OK })]);
    const opening = await opener.open({ lastEventId: '', signal: leaving.signal });
    if (opening.kind !== 'open') throw new Error('the stream was refused');

    const reader = opening.chunks[Symbol.asyncIterator]();
    await reader.next();
    leaving.abort();
    await reader.return?.();

    expect(closes).toBe(1);
    expect(logged).toEqual([]);
  });

  it('rejects with the network failure when the stream breaks, and logs nothing itself', async () => {
    const broken = new ReadableStream<Uint8Array>({
      pull: (controller) => {
        controller.error(new TypeError('connection reset'));
      },
    });
    const { opener, logged } = openerOver([new Response(broken, { status: OK })]);

    const opening = await opener.open({ lastEventId: '', signal: new AbortController().signal });
    const reading = opening.kind === 'open' ? collected(opening.chunks) : Promise.resolve('');

    await expect(reading).rejects.toMatchObject({
      name: 'NetworkFailure',
      failure: 'unreachable',
      message: 'connection reset',
    });
    expect(logged).toEqual([]);
  });
});
