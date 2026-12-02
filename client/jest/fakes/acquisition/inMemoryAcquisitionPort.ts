import type { TrackId } from '@shared/catalog';
import {
  ApiError,
  ContractError,
  NetworkError,
  type FailureKind,
  correlationIdOf,
  failureKindOf,
  isRetryable,
} from '@shared/failure';

import type { AcquisitionPort } from '@features/acquisition';
import {
  AcquisitionFailure,
  type AcquisitionFailureDetails,
  type AcquisitionFailureKind,
} from '@features/acquisition/core/errors';

const NOT_FOUND_STATUS = 404;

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
  if (error instanceof NetworkError) return 'network';
  return 'unknown';
}

export function failureFromWire(error: unknown): AcquisitionFailure {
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
  return new AcquisitionFailure(error instanceof Error ? error.message : String(error), details);
}

export interface MemoryAcquisitionSeed {
  trackIds?: readonly string[];
}

export interface MemoryAcquisitionPort {
  port: AcquisitionPort;
  readonly retried: readonly TrackId[];
}

export function createMemoryAcquisitionPort({
  trackIds = [],
}: MemoryAcquisitionSeed = {}): MemoryAcquisitionPort {
  const seeded = new Set<string>(trackIds);
  const retried: TrackId[] = [];
  return {
    port: {
      retryAcquisition: (trackId) =>
        Promise.resolve().then(() => {
          if (!seeded.has(trackId))
            throw failureFromWire(new ApiError(NOT_FOUND_STATUS, 'track not found'));
          retried.push(trackId);
        }),
    },
    retried,
  };
}
