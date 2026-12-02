import { ApiError, apiFailureClassOf, correlationIdOf, isRetryable } from '@shared/failure';
import {
  AcquisitionFailure,
  type AcquisitionFailureDetails,
} from '@features/acquisition/core/errors';

export function toAcquisitionFailure(error: unknown): AcquisitionFailure {
  const correlationId = correlationIdOf(error);
  const details: AcquisitionFailureDetails = {
    kind: apiFailureClassOf(error),
    retryable: isRetryable(error),
    cause: error,
  };
  if (error instanceof ApiError) {
    details.status = error.status;
    if (error.code !== undefined) details.code = error.code;
  }
  if (correlationId !== undefined) details.correlationId = correlationId;
  const failure = new AcquisitionFailure(
    error instanceof Error ? error.message : String(error),
    details,
  );
  if (error instanceof Error && error.stack !== undefined) failure.stack = error.stack;
  return failure;
}
