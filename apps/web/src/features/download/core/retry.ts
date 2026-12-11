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
};

function refusalOfKind(error: unknown): RetryRefusal {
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
      return 'server';
    case 'conflict':
    case 'limit-reached':
    case 'rejected':
    case 'unknown':
      return 'unknown';
  }
}

export function refusalOf(error: unknown): RetryRefusal {
  const byCode =
    error instanceof ApiError && error.code !== undefined ? CODE_REFUSALS[error.code] : undefined;
  return byCode ?? refusalOfKind(error);
}

export function refusalText(refusal: RetryRefusal): string {
  switch (refusal) {
    case 'already-running':
      return 'This track is already being downloaded. Watch the downloads bar for progress.';
    case 'not-failed':
      return 'This track is no longer marked as failed, so there is nothing to retry.';
    case 'cooling-down':
      return 'This track was tried a moment ago and is cooling down. Wait a little, then retry.';
    case 'rate-limited':
      return 'Too many retries just now. Wait a moment, then retry.';
    case 'paused':
      return 'Downloads are paused or restarting on the server. Retry later.';
    case 'unavailable':
      return 'The service is unavailable right now. Retry in a moment.';
    case 'not-found':
      return 'This track is no longer in your library.';
    case 'signed-out':
      return 'Your session has ended. Sign in again, then retry.';
    case 'offline':
      return 'You seem to be offline, so the retry may not have been sent. Check the connection, then retry.';
    case 'timeout':
      return 'The server took too long to answer, so the retry may or may not have started. Check the downloads bar before retrying again.';
    case 'server':
    case 'unknown':
      return 'The server could not restart this download. Retry in a moment.';
  }
}
