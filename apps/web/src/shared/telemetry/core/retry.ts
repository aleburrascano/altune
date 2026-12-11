import {
  ApiError,
  HTTP_CLIENT_ERROR_STATUS,
  HTTP_REQUEST_TIMEOUT,
  HTTP_SERVER_ERROR_STATUS,
  HTTP_TOO_MANY_REQUESTS,
  HTTP_UNAUTHORIZED,
  NetworkFailure,
} from '@shared/failure';

const BACKOFF_BASE_MS = 2_000;
const BACKOFF_CAP_MS = 300_000;
const MAX_EXPONENT = 30;
const EXPONENT_BASE = 2;
const HALF = 2;

export type SendOutcome = 'sent' | 'dropped' | 'retry' | 'offline';

export type SendFailure =
  | { readonly kind: 'api'; readonly status: number }
  | { readonly kind: 'network' }
  | { readonly kind: 'other' };

const RETRYABLE_CLIENT_STATUSES: ReadonlySet<number> = new Set([
  HTTP_UNAUTHORIZED,
  HTTP_REQUEST_TIMEOUT,
  HTTP_TOO_MANY_REQUESTS,
]);

export function backoffMs(failedPasses: number, random: number): number {
  const exponent = Math.min(Math.max(failedPasses, 1), MAX_EXPONENT) - 1;
  const ceiling = Math.min(BACKOFF_CAP_MS, BACKOFF_BASE_MS * EXPONENT_BASE ** exponent);
  const half = ceiling / HALF;
  return Math.round(half + random * half);
}

export function failureOf(error: unknown): SendFailure {
  if (error instanceof ApiError) return { kind: 'api', status: error.status };
  if (error instanceof NetworkFailure) return { kind: 'network' };
  return { kind: 'other' };
}

export function outcomeOfFailure(failure: SendFailure): SendOutcome {
  if (failure.kind === 'network') return 'offline';
  if (failure.kind === 'other') return 'retry';
  const refused =
    failure.status >= HTTP_CLIENT_ERROR_STATUS &&
    failure.status < HTTP_SERVER_ERROR_STATUS &&
    !RETRYABLE_CLIENT_STATUSES.has(failure.status);
  return refused ? 'dropped' : 'retry';
}

export function flushAllowed(retryAtMs: number, nowMs: number): boolean {
  return retryAtMs <= nowMs;
}
