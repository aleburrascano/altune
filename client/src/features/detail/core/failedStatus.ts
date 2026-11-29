import type { TrackStatus } from '@shared/catalog';
import { isRetryable } from '@shared/failure';

export function failedStatus(message: string, retryable: boolean): TrackStatus {
  return { acquisitionStatus: 'failed', failureMessage: message, retryable };
}

export function failedTrackStatus(error: Error): TrackStatus {
  return failedStatus(error.message, isRetryable(error));
}
