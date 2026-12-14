export type ApiFetch = (input: string, init?: RequestInit) => Promise<Response>;

export type AccessToken = () => Promise<string | null>;

export type ApiQuery = Readonly<Record<string, string | number | undefined>>;

export type ApiWriteMethod = 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export type ApiHeaders = Readonly<Record<string, string>>;

type ApiAccess = 'signed_in' | 'open';

interface ApiRequestBase {
  readonly method: 'GET' | ApiWriteMethod;
  readonly path: string;
  readonly headers?: ApiHeaders;
  readonly body?: string;
  readonly correlationId?: string | undefined;
  readonly access?: ApiAccess;
  readonly keepalive?: boolean;
}

interface BoundedRequest extends ApiRequestBase {
  readonly deadline?: 'bounded';
  readonly signal?: AbortSignal | undefined;
}

interface CallerBoundRequest extends ApiRequestBase {
  readonly deadline: 'caller';
  readonly signal: AbortSignal;
}

export type ApiRequest = BoundedRequest | CallerBoundRequest;

export interface ApiClient {
  get(
    path: string,
    query: ApiQuery,
    signal?: AbortSignal,
    correlationId?: string,
  ): Promise<unknown>;
  send(
    method: ApiWriteMethod,
    path: string,
    body?: unknown,
    headers?: ApiHeaders,
    correlationId?: string,
  ): Promise<unknown>;
  request(request: ApiRequest): Promise<Response>;
}
