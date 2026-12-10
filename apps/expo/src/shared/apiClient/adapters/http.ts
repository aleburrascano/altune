import { isWebPlatform, type Device } from '@shared/device';
import { withinAuthDeadline, type CredentialStamp, type SessionExpiry } from '@shared/auth';
import { CORRELATION_HEADER, newCorrelationId } from '@shared/apiClient/adapters/correlationId';
import type { Random } from '@shared/id';
import { warn } from '@shared/log';
import { startDeadline } from '@shared/timing';
import type { Deadline } from '@shared/timing';
import {
  ApiError,
  ContractError,
  HTTP_UNAUTHORIZED,
  NetworkError,
  fail,
  isAbort,
  isSessionFetchFailure,
  ok,
  type ApiErrorCode,
  type Result,
} from '@shared/failure';
import {
  errorExtrasOf,
  parseErrorBody,
  retryAfterMsOf,
  type ApiErrorBody,
} from '@shared/apiClient/core/wireDecoders';
import { REQUEST_TIMEOUT_MS } from '@shared/apiConfig';
import type { WireSchemas } from '@shared/wire';

type CorrelationId = string | undefined;

type FetchFn = (input: string, init?: RequestInit) => Promise<Response>;

interface StoredSession {
  readonly data: { readonly session: Pick<WireSchemas['TokenBody'], 'access_token'> | null };
  readonly error: { readonly message: string } | null;
}

export interface ApiAuth {
  getSession(): Promise<StoredSession>;
}

export type ApiSessionExpiry = Pick<SessionExpiry, 'stampCredentials' | 'markSessionExpired'>;

export type ApiDevice = Pick<Device, 'platformName' | 'telemetryVersion'>;

interface Transport {
  readonly device: ApiDevice;
  readonly baseUrl: string;
  readonly fetch: FetchFn;
  readonly newCorrelationId: () => string;
  readonly auth: ApiAuth;
  readonly expiry: ApiSessionExpiry;
}

export function systemFetch(input: string, init?: RequestInit): Promise<Response> {
  return fetch(input, init);
}

declare global {
  interface RequestInit {
    timeoutMs?: number;
  }
}

async function authorization(
  auth: ApiAuth,
  path: string,
  correlationId: string | undefined,
): Promise<string> {
  const { data: stored, error } = await withinAuthDeadline(
    auth.getSession(),
    `API ${path} auth lookup`,
    correlationId,
  );
  if (isSessionFetchFailure(error)) {
    throw new NetworkError(
      'transport',
      `API ${path} could not reach the auth server`,
      correlationId,
    );
  }
  const accessToken = stored.session?.access_token;
  if (error != null || accessToken == null) {
    throw new ApiError(
      HTTP_UNAUTHORIZED,
      `API ${path} requires a session: ${error?.message ?? 'no active session'}`,
      undefined,
      correlationId,
    );
  }
  return `Bearer ${accessToken}`;
}

async function send(
  transport: Transport,
  url: string,
  route: string,
  init: RequestInit,
  deadline: Deadline,
  timeoutMs: number,
  correlationId: string | undefined,
): Promise<Response> {
  try {
    return await transport.fetch(url, { ...init, signal: deadline.signal });
  } catch (cause) {
    if (deadline.cancelled()) throw cause;
    if (deadline.expired()) {
      throw new NetworkError(
        'timeout',
        `API ${route} timed out after ${timeoutMs}ms`,
        correlationId,
      );
    }
    if (isAbort(cause)) throw cause;
    throw new NetworkError('transport', `API ${route} is unreachable`, correlationId);
  }
}

async function readJson(response: Response): Promise<Result<unknown, unknown>> {
  try {
    return ok(await response.json());
  } catch (error) {
    return fail(error);
  }
}

async function errorBody(response: Response): Promise<ApiErrorBody> {
  const json = await readJson(response);
  return parseErrorBody(json.ok ? json.value : undefined);
}

const HTTP_ACCEPTED = 202;
const HTTP_NO_CONTENT = 204;
const HTTP_NOT_MODIFIED = 304;

const BODYLESS_STATUSES: ReadonlySet<number> = new Set([
  HTTP_ACCEPTED,
  HTTP_NO_CONTENT,
  HTTP_NOT_MODIFIED,
]);

function truncated(path: string, id: CorrelationId): NetworkError {
  return new NetworkError('transport', `API ${path} returned a truncated response`, id);
}

async function readBody(response: Response, path: string, id: CorrelationId): Promise<unknown> {
  if (BODYLESS_STATUSES.has(response.status)) return undefined;
  try {
    return await response.json();
  } catch (error) {
    warn('[api] response body could not be read', { path: routeOf(path) }, error);
    throw truncated(path, id);
  }
}

interface CodeField {
  code?: ApiErrorCode;
}

function codeField(error: ApiError): CodeField {
  if (error.code === undefined) return {};
  return { code: error.code };
}

interface CorrelationHeaderField {
  [CORRELATION_HEADER]?: string;
}

function correlationHeader(correlationId: string | undefined): CorrelationHeaderField {
  if (correlationId === undefined) return {};
  return { [CORRELATION_HEADER]: correlationId };
}

function failureFields(error: unknown): Record<string, string | number> {
  if (error instanceof ApiError) {
    return { status: error.status, ...codeField(error) };
  }
  if (error instanceof NetworkError) return { failure: error.failure };
  if (error instanceof ContractError) return { error: error.name, at: error.at };
  if (error instanceof Error) return { error: error.name };
  return { error: typeof error };
}

export function logFailure(
  method: string,
  path: string,
  correlationId: string | undefined,
  error: unknown,
): void {
  if (isAbort(error)) return;
  warn('[api] request failed', {
    method,
    path: path.split('?')[0],
    corr_id: correlationId,
    ...failureFields(error),
  });
}

function tunnelWarningHeader(): Record<string, string> {
  if (isWebPlatform()) return {};
  return { 'ngrok-skip-browser-warning': '1' };
}

function headerRecord(headers: HeadersInit | undefined): Record<string, string> {
  if (headers === undefined) return {};
  if (Array.isArray(headers)) return Object.fromEntries(headers);
  if (headers instanceof Headers) return Object.fromEntries(headers.entries());
  return headers;
}

async function requestHeaders(
  { auth, device }: Transport,
  path: string,
  correlationId: string | undefined,
  init?: RequestInit,
): Promise<Record<string, string>> {
  return {
    ...tunnelWarningHeader(),
    ...correlationHeader(correlationId),
    'X-Altune-App-Version': device.telemetryVersion(),
    'X-Altune-Platform': device.platformName(),
    ...headerRecord(init?.headers),
    Authorization: await authorization(auth, path, correlationId),
  };
}

async function apiError(response: Response, path: string, id: CorrelationId): Promise<ApiError> {
  const body = await errorBody(response);
  const retryAfterMs = retryAfterMsOf(response.headers.get('Retry-After'));
  return new ApiError(
    response.status,
    `API ${path} returned ${response.status}`,
    body.code,
    body.instance ?? id,
    errorExtrasOf(body, retryAfterMs),
  );
}

async function receive(
  expiry: ApiSessionExpiry,
  response: Response,
  path: string,
  id: CorrelationId,
  sentWith: CredentialStamp,
): Promise<unknown> {
  if (response.status === HTTP_UNAUTHORIZED) expiry.markSessionExpired(sentWith);
  if (!response.ok) throw await apiError(response, path, id);
  return readBody(response, path, id);
}

const QUERY_SUFFIX_PATTERN = /\?.*/s;

function routeOf(path: string): string {
  return path.replace(QUERY_SUFFIX_PATTERN, '');
}

function timeoutOf(init: RequestInit | undefined): number {
  return init?.timeoutMs ?? REQUEST_TIMEOUT_MS;
}

async function transmit(
  transport: Transport,
  path: string,
  id: CorrelationId,
  init: RequestInit | undefined,
  deadline: Deadline,
): Promise<Response> {
  const route = routeOf(path);
  const headers = await requestHeaders(transport, route, id, init);
  return send(
    transport,
    `${transport.baseUrl}${path}`,
    route,
    { ...init, headers },
    deadline,
    timeoutOf(init),
    id,
  );
}

async function dispatch(
  transport: Transport,
  path: string,
  id: CorrelationId,
  init?: RequestInit,
): Promise<unknown> {
  const sentWith = transport.expiry.stampCredentials();
  const deadline = startDeadline(init?.signal ?? undefined, timeoutOf(init));
  try {
    const response = await transmit(transport, path, id, init, deadline);
    return await receive(transport.expiry, response, routeOf(path), id, sentWith);
  } finally {
    deadline.release();
  }
}

async function fetchJson(transport: Transport, path: string, init?: RequestInit): Promise<unknown> {
  const id = transport.newCorrelationId();
  try {
    return await dispatch(transport, path, id, init);
  } catch (error) {
    logFailure((init?.method ?? 'GET').toUpperCase(), path, id, error);
    throw error;
  }
}

export function signalInit(signal: AbortSignal | undefined): RequestInit | undefined {
  return signal ? { signal } : undefined;
}

type MutationMethod = 'POST' | 'PUT' | 'PATCH' | 'DELETE';

interface MutationInit {
  headers?: Record<string, string>;
  signal?: AbortSignal;
}

function jsonRequest(method: MutationMethod, body: unknown, init?: MutationInit): RequestInit {
  return {
    ...init,
    method,
    headers: { ...init?.headers, 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  };
}

async function sendWithoutSession(
  transport: Transport,
  path: string,
  body: unknown,
  timeoutMs: number,
): Promise<void> {
  const id = transport.newCorrelationId();
  const deadline = startDeadline(undefined, timeoutMs);
  try {
    await send(
      transport,
      `${transport.baseUrl}${path}`,
      routeOf(path),
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      },
      deadline,
      timeoutMs,
      id,
    );
  } finally {
    deadline.release();
  }
}

export interface ApiClientConfig {
  readonly baseUrl: string;
  readonly fetch: FetchFn;
  readonly random: Random;
  readonly auth: ApiAuth;
  readonly expiry: ApiSessionExpiry;
  readonly device: ApiDevice;
}

export interface ApiClient {
  readonly expiry: ApiSessionExpiry;
  authorization(route: string, correlationId: string | undefined): Promise<string>;
  apiFetch(path: string, init?: RequestInit): Promise<unknown>;
  apiSend(
    path: string,
    method: MutationMethod,
    body: unknown,
    init?: MutationInit,
  ): Promise<unknown>;
  apiSendWithoutSession(path: string, body: unknown, timeoutMs: number): Promise<void>;
  newCorrelationId(): string;
  url(path: string): string;
}

export function createApiClient({
  baseUrl,
  fetch: fetchFn,
  random,
  auth,
  expiry,
  device,
}: ApiClientConfig): ApiClient {
  const transport: Transport = {
    device,
    baseUrl,
    fetch: fetchFn,
    newCorrelationId: () => newCorrelationId(random),
    auth,
    expiry,
  };
  function apiFetch(path: string, init?: RequestInit): Promise<unknown> {
    return fetchJson(transport, path, init);
  }
  return {
    expiry,
    authorization: (route, correlationId) => authorization(auth, route, correlationId),
    apiFetch,
    apiSend: (path, method, body, init) => apiFetch(path, jsonRequest(method, body, init)),
    apiSendWithoutSession: (path, body, timeoutMs) =>
      sendWithoutSession(transport, path, body, timeoutMs),
    newCorrelationId: transport.newCorrelationId,
    url: (path) => `${baseUrl}${path}`,
  };
}

export function openStreamRequest(): XMLHttpRequest {
  return new XMLHttpRequest();
}

export function setQueryParam(
  params: URLSearchParams,
  name: string,
  value: string | null | undefined,
): void {
  if (value !== undefined && value !== null && value !== '') params.set(name, value);
}

export function withQuery(path: string, params: URLSearchParams): string {
  const qs = params.toString();
  return qs ? `${path}?${qs}` : path;
}
