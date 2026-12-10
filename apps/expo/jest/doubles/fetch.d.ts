export interface HttpReply {
  status?: number;
  json?: unknown;
  malformed?: boolean;
  headers?: Record<string, string | number>;
}

export interface RecordedRequest {
  url: string;
  path: string;
  query: string;
  method: string;
  headers: Record<string, string>;
  body: string;
  signal: AbortSignal;
}

type Route = string | readonly string[];

export interface HttpDouble {
  abortHanging(): void;
  reset(): void;
  networkOff(): HttpDouble;
  reply(route: Route, response?: HttpReply): HttpDouble;
  replyOnce(route: Route, response?: HttpReply): HttpDouble;
  replyAll(response?: HttpReply): HttpDouble;
  hang(route: Route): HttpDouble;
  hold(route: Route, response?: HttpReply): () => void;
  fail(route: Route, error?: unknown): HttpDouble;
  requests: RecordedRequest[];
  last(): RecordedRequest;
  countFor(route: Route): number;
  abortError(): Error;
  transportError(): Error;
}

export const __http: HttpDouble;

export function fakeFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response>;

export class FakeResponse extends Response {
  constructor(rule: HttpReply);
}
