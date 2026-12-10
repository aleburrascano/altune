import { AuthApiError } from '@shared/auth/adapters/http/auth/api/types';
import type { AuthApiSession, AuthApiUser } from '@shared/auth/adapters/http/auth/api/types';
import type { AuthFetch } from '@shared/auth/adapters/http/auth/fetch';
import { warn } from '@shared/log';
import { wallNow } from '@shared/timing';

const MS_PER_SECOND = 1000;
const HTTP_NO_CONTENT = 204;
const SESSION_MODE_HEADER = 'X-Session-Mode';
const SESSION_MODE_COOKIE = 'cookie';

export type SessionTransport = 'body' | 'cookie';

export type RefreshTokenHandling = 'require' | 'drop' | 'keep-if-present';

export interface AuthApiRequest {
  method: 'GET' | 'POST' | 'PUT';
  path: string;
  query?: Readonly<Record<string, string>> | undefined;
  body?: object;
  accessToken?: string;
}

export type AuthApiOutcome = { ok: true; json: unknown } | { ok: false; error: AuthApiError };

export type AuthApiSend = (request: AuthApiRequest) => Promise<AuthApiOutcome>;

const NO_FIELDS: Readonly<Record<string, unknown>> = Object.freeze({});

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function textField(source: Record<string, unknown>, name: string): string | undefined {
  const value = source[name];
  return typeof value === 'string' && value !== '' ? value : undefined;
}

function numberField(source: Record<string, unknown>, name: string): number | undefined {
  const value = source[name];
  return typeof value === 'number' ? value : undefined;
}

export function queryString(query?: Readonly<Record<string, string>>): string {
  const text = new URLSearchParams(query).toString();
  return text === '' ? '' : `?${text}`;
}

function failureMessage(body: Record<string, unknown>): string {
  return (
    textField(body, 'msg') ??
    textField(body, 'message') ??
    textField(body, 'error_description') ??
    textField(body, 'error') ??
    'the auth server refused the request'
  );
}

function errorFromBody(status: number, body: unknown): AuthApiError {
  const fields = isRecord(body) ? body : NO_FIELDS;
  const code = textField(fields, 'error_code') ?? textField(fields, 'code');
  const weak = Array.isArray(fields['weak_password']) || isRecord(fields['weak_password']);
  const name = weak || code === 'weak_password' ? 'AuthWeakPasswordError' : 'AuthApiError';
  return new AuthApiError(name, failureMessage(fields), status, code);
}

function unreachable(cause: unknown): AuthApiError {
  const message = cause instanceof Error ? cause.message : 'the auth server could not be reached';
  return new AuthApiError('AuthRetryableFetchError', message, 0, undefined);
}

export function sessionMissing(): AuthApiError {
  return new AuthApiError('AuthSessionMissingError', 'Auth session missing!', undefined, undefined);
}

function malformed(status: number): AuthApiError {
  return new AuthApiError(
    'AuthUnknownError',
    'the auth server sent an unreadable reply',
    status,
    undefined,
  );
}

async function readBody(response: Response): Promise<unknown> {
  if (response.status === HTTP_NO_CONTENT) return null;
  try {
    const parsed: unknown = await response.json();
    return parsed;
  } catch (error) {
    warn('[auth] the auth server sent a body that is not JSON', error);
    return undefined;
  }
}

async function outcomeOf(response: Response): Promise<AuthApiOutcome> {
  const body = await readBody(response);
  if (!response.ok) return { ok: false, error: errorFromBody(response.status, body) };
  if (body === undefined) return { ok: false, error: malformed(response.status) };
  return { ok: true, json: body };
}

function headersFor(request: AuthApiRequest, transport: SessionTransport): Record<string, string> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json;charset=UTF-8' };
  if (request.accessToken !== undefined) headers['Authorization'] = `Bearer ${request.accessToken}`;
  if (transport === 'cookie') headers[SESSION_MODE_HEADER] = SESSION_MODE_COOKIE;
  return headers;
}

export function createAuthApiSend(
  baseUrl: string,
  send: AuthFetch,
  transport: SessionTransport = 'body',
): AuthApiSend {
  return async (request) => {
    const url = `${baseUrl}/auth/v1${request.path}${queryString(request.query)}`;
    const init: RequestInit = { method: request.method, headers: headersFor(request, transport) };
    if (transport === 'cookie') init.credentials = 'same-origin';
    if (request.body !== undefined) init.body = JSON.stringify(request.body);
    try {
      return await outcomeOf(await send(url, init));
    } catch (cause) {
      return { ok: false, error: unreachable(cause) };
    }
  };
}

export function readUser(value: unknown): AuthApiUser | null {
  if (!isRecord(value)) return null;
  const id = textField(value, 'id');
  if (id === undefined) return null;
  const identities = Array.isArray(value['identities']) ? value['identities'] : undefined;
  return { id, email: textField(value, 'email'), identities };
}

export function readSession(
  value: unknown,
  handling: RefreshTokenHandling = 'require',
): AuthApiSession | null {
  if (!isRecord(value)) return null;
  const accessToken = textField(value, 'access_token');
  const refreshToken = handling === 'drop' ? undefined : textField(value, 'refresh_token');
  const user = readUser(value['user']);
  if (accessToken === undefined || user === null) return null;
  if (handling === 'require' && refreshToken === undefined) return null;
  const expiresIn = numberField(value, 'expires_in') ?? 0;
  const expiresAt =
    numberField(value, 'expires_at') ?? Math.floor(wallNow() / MS_PER_SECOND) + expiresIn;
  return {
    access_token: accessToken,
    refresh_token: refreshToken,
    expires_in: expiresIn,
    expires_at: expiresAt,
    token_type: textField(value, 'token_type') ?? 'bearer',
    user,
  };
}

export function unreadableReply(): AuthApiError {
  return malformed(0);
}
