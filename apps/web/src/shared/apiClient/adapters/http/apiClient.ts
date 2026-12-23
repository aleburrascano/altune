import {
  CORRELATION_HEADER,
  correlationIdOfReply,
} from '@shared/apiClient/adapters/http/correlation';
import { fieldsOf, textOrNull } from '@shared/apiClient/core/decode';
import type {
  AccessToken,
  ApiCall,
  ApiClient,
  ApiFetch,
  ApiHeaders,
  ApiQuery,
  ApiWriteMethod,
} from '@shared/apiClient/ports/apiClient';
import {
  ApiError,
  ContractError,
  HTTP_UNAUTHORIZED,
  NetworkFailure,
  waitMsOf,
} from '@shared/failure';
import type { Deadline } from '@shared/timing';
import { startDeadline, wallNow } from '@shared/timing';

const API_TIMEOUT_MS = 15_000;
const HTTP_NO_CONTENT = 204;
const HTTP_ACCEPTED = 202;
const JSON_TYPE = 'application/json';
const NO_HEADERS: ApiHeaders = {};

export interface ApiClientConfig {
  readonly baseUrl: string;
}

export interface ApiClientParts {
  readonly fetch: ApiFetch;
  readonly accessToken: AccessToken;
  readonly newCorrelationId: () => string;
}

function withQuery(path: string, query: ApiQuery): string {
  const params = new URLSearchParams();
  for (const [name, value] of Object.entries(query)) {
    if (value !== undefined) params.set(name, String(value));
  }
  const text = params.toString();
  return text === '' ? path : `${path}?${text}`;
}

async function readJson(response: Response): Promise<unknown> {
  try {
    const body: unknown = await response.json();
    return body;
  } catch (cause) {
    throw new ContractError(response.url, `the reply is not JSON (${String(cause)})`);
  }
}

export async function refusalOfReply(response: Response): Promise<ApiError> {
  const correlationId = correlationIdOfReply(response);
  const waitMs = waitMsOf(response.headers.get('Retry-After'), wallNow());
  try {
    const fields = fieldsOf(await readJson(response), 'problem');
    const detail = textOrNull(fields.detail, 'detail') ?? response.statusText;
    const code = textOrNull(fields.code, 'code') ?? undefined;
    const title = textOrNull(fields.title, 'title') ?? undefined;
    return new ApiError(response.status, detail, code, correlationId, { title, waitMs });
  } catch (cause) {
    if (cause instanceof ApiError) throw cause;
    return new ApiError(response.status, response.statusText, undefined, correlationId, { waitMs });
  }
}

async function replyOf(response: Response): Promise<unknown> {
  if (!response.ok) throw await refusalOfReply(response);
  if (response.status === HTTP_NO_CONTENT || response.status === HTTP_ACCEPTED) return null;
  return readJson(response);
}

function failureOf(cause: unknown, own: AbortSignal, caller: AbortSignal | undefined): unknown {
  if (cause instanceof ApiError || cause instanceof ContractError) return cause;
  if (caller?.aborted === true) return cause;
  return new NetworkFailure(
    own.aborted ? 'timeout' : 'unreachable',
    cause instanceof Error ? cause.message : 'the request failed',
  );
}

async function bearerOf(accessToken: AccessToken): Promise<string> {
  const token = await accessToken();
  if (token === null) throw new ApiError(HTTP_UNAUTHORIZED, 'no signed-in session', undefined);
  return `Bearer ${token}`;
}

function callerBound(signal: AbortSignal): Deadline {
  return { signal, release: () => undefined };
}

function initOf(request: ApiCall, headers: Headers, signal: AbortSignal): RequestInit {
  const init: RequestInit = { method: request.method, headers, signal };
  if (request.body !== undefined) init.body = request.body;
  if (request.keepalive === true) init.keepalive = true;
  return init;
}

export function createApiClient(config: ApiClientConfig, parts: ApiClientParts): ApiClient {
  async function headersOf(request: ApiCall): Promise<Headers> {
    const headers = new Headers({ Accept: JSON_TYPE, ...request.headers });
    if (request.access !== 'open') headers.set('Authorization', await bearerOf(parts.accessToken));
    headers.set(CORRELATION_HEADER, request.correlationId ?? parts.newCorrelationId());
    return headers;
  }

  async function exchange<T>(
    request: ApiCall,
    startBound: () => Deadline,
    read: (response: Response) => Promise<T>,
  ): Promise<T> {
    const headers = await headersOf(request);
    const deadline = startBound();
    try {
      const response = await parts.fetch(
        `${config.baseUrl}${request.path}`,
        initOf(request, headers, deadline.signal),
      );
      return await read(response);
    } catch (cause) {
      throw failureOf(cause, deadline.signal, request.signal);
    } finally {
      deadline.release();
    }
  }

  function call(request: ApiCall): Promise<unknown> {
    return exchange(request, () => startDeadline(request.signal, API_TIMEOUT_MS), replyOf);
  }

  return {
    get: (path, query, signal, correlationId) =>
      call({ method: 'GET', path: withQuery(path, query), signal, correlationId }),
    send: (method: ApiWriteMethod, path, body, headers = NO_HEADERS, correlationId) =>
      call(
        body === undefined
          ? { method, path, headers, correlationId }
          : {
              method,
              path,
              body: JSON.stringify(body),
              headers: { ...headers, 'Content-Type': JSON_TYPE },
              correlationId,
            },
      ),
    call,
    request: (request) =>
      exchange(
        request,
        () => callerBound(request.signal),
        (response) => Promise.resolve(response),
      ),
  };
}
