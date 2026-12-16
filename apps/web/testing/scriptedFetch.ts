import type { AuthFetch } from '@shared/auth';

const HTTP_NO_CONTENT = 204;
const HTTP_ACCEPTED = 202;

export interface RecordedRequest {
  readonly url: string;
  readonly method: string | undefined;
  readonly headers: Readonly<Record<string, string>>;
  readonly credentials: RequestCredentials | undefined;
  readonly keepalive: boolean | undefined;
  readonly body: unknown;
}

type ReplyUntilAborted = (signal: AbortSignal) => Promise<Response>;

export type ScriptedReply = Response | Error | ReplyUntilAborted;

export interface ScriptedFetch {
  readonly fetch: AuthFetch;
  readonly requests: RecordedRequest[];
}

export function jsonReply(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

export function textReply(status: number, body: string): Response {
  return new Response(body, { status });
}

export function emptyReply(): Response {
  return new Response(null, { status: HTTP_NO_CONTENT });
}

export function acceptedReply(): Response {
  return new Response(null, { status: HTTP_ACCEPTED });
}

function whenAborted(signal: AbortSignal, act: (reason: Error) => void): void {
  function stop(): void {
    act(Object.assign(new Error('aborted'), { name: 'AbortError' }));
  }
  if (signal.aborted) stop();
  else signal.addEventListener('abort', stop, { once: true });
}

export function silentReply(): ScriptedReply {
  return (signal) =>
    new Promise<Response>((_resolve, reject) => {
      whenAborted(signal, reject);
    });
}

export function stalledBodyReply(status: number): ScriptedReply {
  return (signal) => {
    const body = new ReadableStream<Uint8Array>({
      start: (controller) => {
        whenAborted(signal, (reason) => {
          controller.error(reason);
        });
      },
    });
    return Promise.resolve(new Response(body, { status }));
  };
}

function headersOf(init: RequestInit | undefined): Record<string, string> {
  return Object.fromEntries(new Headers(init?.headers).entries());
}

function bodyOf(init: RequestInit | undefined): unknown {
  if (typeof init?.body !== 'string') return undefined;
  const parsed: unknown = JSON.parse(init.body);
  return parsed;
}

export function scriptedFetch(replies: readonly ScriptedReply[]): ScriptedFetch {
  const requests: RecordedRequest[] = [];
  const queue = [...replies];
  return {
    requests,
    fetch: (url, init) => {
      requests.push({
        url,
        method: init?.method,
        headers: headersOf(init),
        credentials: init?.credentials,
        keepalive: init?.keepalive,
        body: bodyOf(init),
      });
      const next = queue.shift();
      if (next === undefined) return Promise.reject(new Error(`no reply scripted for ${url}`));
      if (typeof next === 'function') return next(init?.signal ?? new AbortController().signal);
      return next instanceof Error ? Promise.reject(next) : Promise.resolve(next);
    },
  };
}
