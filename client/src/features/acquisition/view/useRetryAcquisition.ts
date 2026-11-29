import type { MutationKey, UseMutationResult } from '@tanstack/react-query';

import { useAppMutation } from '@shared/query';
import type { TrackId } from '@shared/catalog';
import { guardedMutationOptions } from '@shared/session';
import {
  recordRetryRequest,
  retryFailureOutcome,
  type RetryEntryPoint,
} from '@features/acquisition/core/acquisitionTelemetry';
import { asAcquisitionFailure, type AcquisitionFailure } from '@features/acquisition/core/errors';
import type { AcquisitionPort } from '@features/acquisition/ports/ports';
import { useAcquisitionPort } from '@features/acquisition/view/AcquisitionProvider';

export type RetryOptions<TContext extends object> = {
  action: string;
  entryPoint: RetryEntryPoint | undefined;
  mutationKey?: MutationKey;
  onMutate: (trackId: TrackId) => TContext;
  onError: (failure: AcquisitionFailure, trackId: TrackId, context: TContext) => void;
};

async function sendRetry(
  port: AcquisitionPort,
  trackId: TrackId,
  entryPoint: RetryEntryPoint | undefined,
) {
  recordRetryRequest(trackId, entryPoint, { kind: 'sent' });
  await port.retryAcquisition(trackId);
  recordRetryRequest(trackId, entryPoint, { kind: 'succeeded' });
}

type Fenced<TContext> = TContext & { epoch: number };

function recordedFailure<TContext extends object>(
  entryPoint: RetryEntryPoint | undefined,
  onError: RetryOptions<TContext>['onError'],
) {
  return (error: Error, trackId: TrackId, context: Fenced<TContext>): void => {
    const failure = asAcquisitionFailure(error);
    recordRetryRequest(trackId, entryPoint, retryFailureOutcome(failure));
    onError(failure, trackId, context);
  };
}

function retryOptions<TContext extends object>(
  port: AcquisitionPort,
  options: RetryOptions<TContext>,
) {
  return guardedMutationOptions({
    mutationFn: (trackId: TrackId) => sendRetry(port, trackId, options.entryPoint),
    onMutate: options.onMutate,
    onError: recordedFailure(options.entryPoint, options.onError),
  });
}

export function useRetryAcquisition<TContext extends object>(
  options: RetryOptions<TContext>,
): UseMutationResult<void, Error, TrackId, Fenced<TContext>> {
  const port = useAcquisitionPort();
  return useAppMutation({
    ...retryOptions(port, options),
    ...(options.mutationKey ? { mutationKey: options.mutationKey } : {}),
    action: options.action,
    trackIdOf: (trackId: TrackId) => trackId,
  });
}
