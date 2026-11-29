import type { TrackId } from '@shared/catalog';
import { ApiError } from '@shared/failure';

import type { AcquisitionPort } from '@features/acquisition';
import { toAcquisitionFailure } from '@features/acquisition/adapters/http/mapping';

const NOT_FOUND_STATUS = 404;

export function failureFromWire(error: unknown): Error {
  return toAcquisitionFailure(error);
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
            throw toAcquisitionFailure(new ApiError(NOT_FOUND_STATUS, 'track not found'));
          retried.push(trackId);
        }),
    },
    retried,
  };
}
