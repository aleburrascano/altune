import { strings } from '@generated/strings';
import type { NetworkFailure } from '@shared/failure';
import { API_ERROR, ApiError, failureKindOf } from '@shared/failure';

export type RetryRefusal =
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

export type RetryOutcome =
  | { readonly kind: 'started' }
  | { readonly kind: 'refused'; readonly refusal: RetryRefusal };

const CODE_REFUSALS: Readonly<Record<string, RetryRefusal>> = {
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

function refusalOfKind(error: RefusedCall): RetryRefusal {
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

export function refusalOf(error: RefusedCall): RetryRefusal {
  const byCode =
    error instanceof ApiError && error.code !== undefined ? CODE_REFUSALS[error.code] : undefined;
  return byCode ?? refusalOfKind(error);
}

export function refusalText(refusal: RetryRefusal): string {
  switch (refusal) {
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
