import type { AuthApiError, AuthSession, AuthUser } from '@shared/auth/core/authTypes';
import { isRecord, numberField, recordField, textField } from '@shared/auth/core/fields';
import type { FailureKind } from '@shared/failure';
import { kindOfStatus } from '@shared/failure';

const EXPIRY_MARGIN_S = 90;
const MS_PER_SECOND = 1000;
const TOKEN_TYPE: AuthSession['token_type'] = 'bearer';

export const MIN_RENEWAL_DELAY_MS = 30_000;
const MAX_RENEWAL_DELAY_MS = 86_400_000;
export const SIGNED_OUT_MARK = '1';

const KEPT_ON_REFRESH_FAILURE: ReadonlySet<FailureKind> = new Set([
  'server',
  'rate-limited',
  'timeout',
]);

function readUser(value: unknown): AuthUser | null {
  if (!isRecord(value)) return null;
  const id = textField(value, 'id');
  if (id === undefined) return null;
  return { id, email: textField(value, 'email') };
}

export function readSession(value: unknown, nowMs: number): AuthSession | null {
  if (!isRecord(value)) return null;
  const accessToken = textField(value, 'access_token');
  const user = readUser(value.user);
  if (accessToken === undefined || user === null) return null;
  const expiresIn = numberField(value, 'expires_in') ?? 0;
  return {
    access_token: accessToken,
    expires_in: expiresIn,
    expires_at: numberField(value, 'expires_at') ?? Math.floor(nowMs / MS_PER_SECOND) + expiresIn,
    token_type: TOKEN_TYPE,
    user,
  };
}

export function isWeakPasswordSession(value: unknown): boolean {
  if (!isRecord(value) || textField(value, 'access_token') === undefined) return false;
  if (recordField(value, 'user') === undefined) return false;
  return recordField(value, 'weak_password') !== undefined;
}

export function isFresh(session: AuthSession, nowMs: number): boolean {
  return session.expires_at - EXPIRY_MARGIN_S > Math.floor(nowMs / MS_PER_SECOND);
}

export function renewalDelayMs(session: AuthSession, nowMs: number): number {
  const untilMargin = (session.expires_at - EXPIRY_MARGIN_S) * MS_PER_SECOND - nowMs;
  return Math.min(MAX_RENEWAL_DELAY_MS, Math.max(MIN_RENEWAL_DELAY_MS, untilMargin));
}

export function isSameSession(held: AuthSession | null, sent: AuthSession | null): boolean {
  if (sent === null || held === null) return held === sent;
  return held.access_token === sent.access_token;
}

export function isDefinitiveRefusal(error: AuthApiError): boolean {
  if (error.name !== 'AuthApiError' || error.status === undefined) return false;
  return !KEPT_ON_REFRESH_FAILURE.has(kindOfStatus(error.status));
}
