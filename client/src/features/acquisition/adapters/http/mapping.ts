import {
  ApiError,
  ContractError,
  NetworkError,
  type FailureKind,
  correlationIdOf,
  failureKindOf,
  isRetryable,
  isSessionFetchFailure,
} from '@shared/failure';
import {
  AcquisitionFailure,
  type AcquisitionFailureDetails,
  type AcquisitionFailureKind,
} from '@features/acquisition/core/errors';

const KIND_OF_API_FAILURE: Partial<Record<FailureKind, AcquisitionFailureKind>> = {
  unauthorized: 'auth',
  'not-found': 'not-found',
  'rate-limited': 'server',
  server: 'server',
  timeout: 'server',
};

function kindOf(error: unknown): AcquisitionFailureKind {
  if (error instanceof ApiError) return KIND_OF_API_FAILURE[failureKindOf(error)] ?? 'unknown';
  if (error instanceof ContractError) return 'server';
  if (error instanceof NetworkError || isSessionFetchFailure(error)) return 'network';
  return 'unknown';
}

export function toAcquisitionFailure(error: unknown): AcquisitionFailure {
  const correlationId = correlationIdOf(error);
  const details: AcquisitionFailureDetails = {
    kind: kindOf(error),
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
