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

export type ScriptedReply = Response | Error;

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
      return next instanceof Error ? Promise.reject(next) : Promise.resolve(next);
    },
  };
}
