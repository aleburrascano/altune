import { strings } from '@generated/strings';
import type { NetworkFailure } from '@shared/failure';
import { API_ERROR, ApiError, failureKindOf } from '@shared/failure';

type RefusalKind =
  | 'already-running'
  | 'not-failed'
  | 'cooling-down'
  | 'rate-limited'
  | 'paused'
  | 'unavailable'
  | 'not-found'
  | 'signed-out'
  | 'offline'
  | 'timeout'
  | 'server'
  | 'unknown';

type WaitingKind = 'cooling-down' | 'rate-limited';

interface WaitingRefusal {
  readonly kind: WaitingKind;
  readonly waitMs: number;
}

export type RetryRefusal = RefusalKind | WaitingRefusal;

export interface TimedRefusal extends WaitingRefusal {
  readonly endsAt: number;
}

export type RowRefusal = RefusalKind | TimedRefusal;

export type RetryOutcome =
  | { readonly kind: 'started' }
  | { readonly kind: 'refused'; readonly refusal: RetryRefusal };

const MS_PER_SECOND = 1_000;
const SECONDS_PER_MINUTE = 60;
const MAX_SPOKEN_SECONDS = 90;

const CODE_REFUSALS: Readonly<Record<string, RefusalKind>> = {
  [API_ERROR.acquisitionJobInFlight]: 'already-running',
  [API_ERROR.downloadJobInFlight]: 'already-running',
  [API_ERROR.acquisitionRetryNotFailed]: 'not-failed',
  [API_ERROR.downloadRetryNotFailed]: 'not-failed',
  [API_ERROR.acquisitionCooldownActive]: 'cooling-down',
  [API_ERROR.downloadCooldownActive]: 'cooling-down',
  [API_ERROR.authThrottled]: 'rate-limited',
  [API_ERROR.acquisitionShuttingDown]: 'paused',
  [API_ERROR.downloadShuttingDown]: 'paused',
  [API_ERROR.acquisitionPaused]: 'paused',
  [API_ERROR.downloadPaused]: 'paused',
  [API_ERROR.authUnavailable]: 'unavailable',
  [API_ERROR.serviceUnavailable]: 'unavailable',
};

type RefusedCall = ApiError | NetworkFailure;

function refusalKindOf(error: RefusedCall): RefusalKind {
  switch (failureKindOf(error)) {
    case 'offline':
      return 'offline';
    case 'timeout':
      return 'timeout';
    case 'unauthorized':
      return 'signed-out';
    case 'not-found':
      return 'not-found';
    case 'rate-limited':
      return 'rate-limited';
    case 'server':
    case 'conflict':
    case 'limit-reached':
    case 'rejected':
    case 'unknown':
      return 'server';
  }
}

function endsByWaiting(kind: RefusalKind): kind is WaitingKind {
  return kind === 'cooling-down' || kind === 'rate-limited';
}

export function refusalOf(error: RefusedCall): RetryRefusal {
  if (!(error instanceof ApiError)) return refusalKindOf(error);
  const byCode = error.code === undefined ? undefined : CODE_REFUSALS[error.code];
  const kind = byCode ?? refusalKindOf(error);
  const { waitMs = 0 } = error;
  return endsByWaiting(kind) && waitMs > 0 ? { kind, waitMs } : kind;
}

export function isSongGone(refusal: RetryRefusal | RowRefusal): boolean {
  return refusal === 'not-found';
}

export function refusalName(refusal: RetryRefusal): string {
  return typeof refusal === 'string' ? refusal : refusal.kind;
}

export function refusedAt(refusal: RetryRefusal, now: number): RowRefusal {
  return typeof refusal === 'string' ? refusal : { ...refusal, endsAt: now + refusal.waitMs };
}

function msLeft({ endsAt }: TimedRefusal, now: number): number {
  return Math.max(endsAt - now, 0);
}

function secondsOf(ms: number): number {
  return Math.ceil(ms / MS_PER_SECOND);
}

export function msToNextSecond(refusal: RowRefusal, now: number): number | null {
  if (typeof refusal === 'string') return null;
  const left = msLeft(refusal, now);
  return left === 0 ? null : left - (secondsOf(left) - 1) * MS_PER_SECOND;
}

function waitText(seconds: number): string {
  return seconds <= MAX_SPOKEN_SECONDS
    ? strings.download.retry.wait.seconds.count({ count: seconds })
    : strings.download.retry.wait.minutes.count({
        count: Math.ceil(seconds / SECONDS_PER_MINUTE),
      });
}

function waitingText(kind: WaitingKind, seconds: number): string {
  const wait = waitText(seconds);
  switch (kind) {
    case 'cooling-down':
      return strings.download.retry.wait.coolingDown.failed({ wait });
    case 'rate-limited':
      return strings.download.retry.wait.rateLimited.failed({ wait });
  }
}

function waitOverText(kind: WaitingKind): string {
  switch (kind) {
    case 'cooling-down':
      return strings.download.retry.waitOver.coolingDown.status;
    case 'rate-limited':
      return strings.download.retry.waitOver.rateLimited.status;
  }
}

export function isWaitOver(refusal: RowRefusal, now: number): boolean {
  return typeof refusal !== 'string' && msLeft(refusal, now) === 0;
}

export function refusalText(refusal: RowRefusal, now: number): string {
  if (typeof refusal === 'string') return kindText(refusal);
  const { kind } = refusal;
  return isWaitOver(refusal, now)
    ? waitOverText(kind)
    : waitingText(kind, secondsOf(msLeft(refusal, now)));
}

export function refusalWords(refusal: RetryRefusal): string {
  const now = 0;
  return refusalText(refusedAt(refusal, now), now);
}

export function spokenRefusal(refusal: RowRefusal, now: number): string {
  if (typeof refusal === 'string') return kindText(refusal);
  if (isWaitOver(refusal, now)) return strings.download.retry.waitOver.label;
  const isNew = secondsOf(msLeft(refusal, now)) === secondsOf(refusal.waitMs);
  return isNew ? refusalText(refusal, now) : '';
}

function kindText(kind: RefusalKind): string {
  switch (kind) {
    case 'already-running':
      return strings.download.retry.alreadyRunning.failed;
    case 'not-failed':
      return strings.download.retry.notFailed.failed;
    case 'cooling-down':
      return strings.download.retry.coolingDown.failed;
    case 'rate-limited':
      return strings.download.retry.rateLimited.failed;
    case 'paused':
      return strings.download.retry.paused.failed;
    case 'unavailable':
      return strings.download.retry.unavailable.failed;
    case 'not-found':
      return strings.download.retry.gone.failed;
    case 'signed-out':
      return strings.download.retry.signedOut.failed;
    case 'offline':
      return strings.download.retry.offline.failed;
    case 'timeout':
      return strings.download.retry.timeout.failed;
    case 'server':
      return strings.download.retry.server.failed;
    case 'unknown':
      return strings.download.retry.failed({ reason: strings.error.kind.unknown.body });
  }
}
