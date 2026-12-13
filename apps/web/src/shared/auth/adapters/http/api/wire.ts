import type { components, paths } from '@generated/wire.generated';
import { route } from '@shared/apiClient';
import { AuthApiError } from '@shared/auth/core/authTypes';
import { isRecord, textField, weakReasonsOf } from '@shared/auth/core/fields';
import type { AuthFetch } from '@shared/auth/ports/fetch';
import { warn } from '@shared/log';

const HTTP_NO_CONTENT = 204;
const SESSION_MODE_HEADER = 'X-Session-Mode';
const SESSION_MODE_COOKIE = 'cookie';
const UNREACHABLE_STATUS = 0;
const NO_FIELDS: Readonly<Record<string, unknown>> = Object.freeze({});

export type TokenQuery = paths['/auth/v1/token']['post']['parameters']['query'];
export type LogoutQuery = NonNullable<paths['/auth/v1/logout']['post']['parameters']['query']>;

interface RedirectQuery {
  readonly redirect_to: string;
}

export type AuthApiRequest =
  | {
      readonly path: '/token';
      readonly query: TokenQuery;
      readonly body: components['schemas']['TokenRequest'];
    }
  | {
      readonly path: '/logout';
      readonly query: LogoutQuery;
      readonly accessToken: string;
    }
  | {
      readonly path: '/signup';
      readonly query: RedirectQuery;
      readonly body: components['schemas']['SignUpRequest'];
    }
  | {
      readonly path: '/recover';
      readonly query: RedirectQuery;
      readonly body: components['schemas']['RecoverRequest'];
    }
  | {
      readonly path: '/verify';
      readonly body: components['schemas']['VerifyRequest'];
    }
  | {
      readonly path: '/user';
      readonly accessToken: string;
      readonly body: components['schemas']['UpdateUserRequest'];
    };

export type AuthApiOutcome =
  | { readonly ok: true; readonly json: unknown }
  | { readonly ok: false; readonly error: AuthApiError };

export type AuthApiSend = (request: AuthApiRequest) => Promise<AuthApiOutcome>;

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
  return new AuthApiError(
    'AuthApiError',
    failureMessage(fields),
    status,
    code,
    weakReasonsOf(fields),
  );
}

function unreachable(cause: unknown): AuthApiError {
  const message = cause instanceof Error ? cause.message : 'the auth server could not be reached';
  return new AuthApiError('AuthRetryableFetchError', message, UNREACHABLE_STATUS, undefined);
}

export function unreadableReply(status: number): AuthApiError {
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
  if (body === undefined) return { ok: false, error: unreadableReply(response.status) };
  return { ok: true, json: body };
}

function headersFor(request: AuthApiRequest): Record<string, string> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json;charset=UTF-8',
    [SESSION_MODE_HEADER]: SESSION_MODE_COOKIE,
  };
  if (request.path === '/logout' || request.path === '/user') {
    headers.Authorization = `Bearer ${request.accessToken}`;
  }
  return headers;
}

function queryOf(request: AuthApiRequest): URLSearchParams {
  const query = new URLSearchParams();
  if (request.path === '/verify' || request.path === '/user') return query;
  Object.entries(request.query).forEach(([name, value]) => {
    if (typeof value === 'string') query.set(name, value);
  });
  return query;
}

function bodyOf(request: AuthApiRequest): string | undefined {
  switch (request.path) {
    case '/logout':
      return undefined;
    case '/token':
    case '/signup':
    case '/recover':
    case '/verify':
    case '/user':
      return JSON.stringify(request.body);
  }
}

function pathOf(request: AuthApiRequest): string {
  switch (request.path) {
    case '/token':
      return route('/auth/v1/token');
    case '/logout':
      return route('/auth/v1/logout');
    case '/signup':
      return route('/auth/v1/signup');
    case '/recover':
      return route('/auth/v1/recover');
    case '/verify':
      return route('/auth/v1/verify');
    case '/user':
      return route('/auth/v1/user');
  }
}

function urlFor(baseUrl: string, request: AuthApiRequest): string {
  const query = queryOf(request).toString();
  return `${baseUrl}${pathOf(request)}${query === '' ? '' : `?${query}`}`;
}

function initFor(request: AuthApiRequest): RequestInit {
  const init: RequestInit = {
    method: request.path === '/user' ? 'PUT' : 'POST',
    headers: headersFor(request),
    credentials: 'same-origin',
  };
  const body = bodyOf(request);
  if (body !== undefined) init.body = body;
  return init;
}

export function createAuthApiSend(baseUrl: string, send: AuthFetch): AuthApiSend {
  return async (request) => {
    try {
      return await outcomeOf(await send(urlFor(baseUrl, request), initFor(request)));
    } catch (cause) {
      return { ok: false, error: unreachable(cause) };
    }
  };
}
