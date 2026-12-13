import {
  CORRELATION_HEADER,
  correlationIdOfReply,
} from '@shared/apiClient/adapters/http/correlation';
import { fieldsOf, textOrNull } from '@shared/apiClient/core/decode';
import type {
  AccessToken,
  ApiClient,
  ApiFetch,
  ApiHeaders,
  ApiQuery,
  ApiWriteMethod,
} from '@shared/apiClient/ports/apiClient';
import { ApiError, ContractError, HTTP_UNAUTHORIZED, NetworkFailure } from '@shared/failure';
import { startDeadline } from '@shared/timing';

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

function urlFor(baseUrl: string, path: string, query: ApiQuery): string {
  const params = new URLSearchParams();
  for (const [name, value] of Object.entries(query)) {
    if (value !== undefined) params.set(name, String(value));
  }
  const text = params.toString();
  return text === '' ? `${baseUrl}${path}` : `${baseUrl}${path}?${text}`;
}

async function readJson(response: Response): Promise<unknown> {
  try {
    const body: unknown = await response.json();
    return body;
  } catch (cause) {
    throw new ContractError(response.url, `the reply is not JSON (${String(cause)})`);
  }
}

async function problemOf(response: Response): Promise<ApiError> {
  const correlationId = correlationIdOfReply(response);
  try {
    const fields = fieldsOf(await readJson(response), 'problem');
    const detail = textOrNull(fields.detail, 'detail') ?? response.statusText;
    const code = textOrNull(fields.code, 'code') ?? undefined;
    const title = textOrNull(fields.title, 'title') ?? undefined;
    return new ApiError(response.status, detail, code, correlationId, title);
  } catch (cause) {
    if (cause instanceof ApiError) throw cause;
    return new ApiError(response.status, response.statusText, undefined, correlationId);
  }
}

async function replyOf(response: Response): Promise<unknown> {
  if (!response.ok) throw await problemOf(response);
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

async function authorizedHeaders(accessToken: AccessToken): Promise<Record<string, string>> {
  const token = await accessToken();
  if (token === null) throw new ApiError(HTTP_UNAUTHORIZED, 'no signed-in session', undefined);
  return { Authorization: `Bearer ${token}`, Accept: JSON_TYPE };
}

export function createApiClient(config: ApiClientConfig, parts: ApiClientParts): ApiClient {
  async function exchange(
    url: string,
    init: RequestInit,
    caller: AbortSignal | undefined,
    correlationId: string | undefined,
  ): Promise<unknown> {
    const headers = new Headers(init.headers);
    for (const [name, value] of Object.entries(await authorizedHeaders(parts.accessToken))) {
      headers.set(name, value);
    }
    headers.set(CORRELATION_HEADER, correlationId ?? parts.newCorrelationId());
    const deadline = startDeadline(caller, API_TIMEOUT_MS);
    try {
      return await replyOf(await parts.fetch(url, { ...init, headers, signal: deadline.signal }));
    } catch (cause) {
      throw failureOf(cause, deadline.signal, caller);
    } finally {
      deadline.release();
    }
  }

  return {
    get: (path, query, signal, correlationId) =>
      exchange(urlFor(config.baseUrl, path, query), { method: 'GET' }, signal, correlationId),
    send: (method: ApiWriteMethod, path, body, headers = NO_HEADERS, correlationId) =>
      exchange(
        urlFor(config.baseUrl, path, {}),
        body === undefined
          ? { method, headers }
          : {
              method,
              body: JSON.stringify(body),
              headers: { ...headers, 'Content-Type': JSON_TYPE },
            },
        undefined,
        correlationId,
      ),
  };
}
