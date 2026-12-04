import type { MutationKey } from '@tanstack/react-query';

import type { AppMutationOptions } from '@shared/query';
import type { TrackId } from '@shared/catalog';
import { guardedMutationOptions, type SessionFenced, type SessionLifecycle } from '@shared/session';
import {
  retryFailureOutcome,
  type AcquisitionTelemetryRecorder,
  type RetryEntryPoint,
} from '@features/acquisition/core/acquisitionTelemetry';
import { asAcquisitionFailure, type AcquisitionFailure } from '@features/acquisition/core/errors';
import type { AcquisitionPort } from '@features/acquisition/ports/ports';

export interface RetryOptions<TContext extends object> {
  action: string;
  entryPoint: RetryEntryPoint | undefined;
  mutationKey?: MutationKey;
  onMutate: (trackId: TrackId) => TContext;
  onError: (failure: AcquisitionFailure, trackId: TrackId, context: TContext) => void;
}

type RecordRetryRequest = AcquisitionTelemetryRecorder['recordRetryRequest'];

interface RetryTelemetry {
  retryRequest: RecordRetryRequest;
}

async function sendRetry(
  port: AcquisitionPort,
  recordRetryRequest: RecordRetryRequest,
  trackId: TrackId,
  entryPoint: RetryEntryPoint | undefined,
) {
  recordRetryRequest(trackId, entryPoint, { kind: 'sent' });
  await port.retryAcquisition(trackId);
  recordRetryRequest(trackId, entryPoint, { kind: 'succeeded' });
}

function recordedFailure<TContext extends object>(
  recordRetryRequest: RecordRetryRequest,
  entryPoint: RetryEntryPoint | undefined,
  onError: RetryOptions<TContext>['onError'],
) {
  return (error: Error, trackId: TrackId, context: SessionFenced<TContext>): void => {
    const failure = asAcquisitionFailure(error);
    recordRetryRequest(trackId, entryPoint, retryFailureOutcome(failure));
    onError(failure, trackId, context);
  };
}

function guardedRetry<TContext extends object>(
  session: SessionLifecycle,
  port: AcquisitionPort,
  recordRetryRequest: RecordRetryRequest,
  options: RetryOptions<TContext>,
) {
  return guardedMutationOptions(session, {
    mutationFn: (trackId: TrackId) =>
      sendRetry(port, recordRetryRequest, trackId, options.entryPoint),
    onMutate: options.onMutate,
    onError: recordedFailure(recordRetryRequest, options.entryPoint, options.onError),
  });
}

export function retryAcquisitionMutation<TContext extends object>(
  session: SessionLifecycle,
  port: AcquisitionPort,
  telemetry: RetryTelemetry,
  options: RetryOptions<TContext>,
): AppMutationOptions<void, Error, TrackId, SessionFenced<TContext>> {
  return {
    ...guardedRetry(session, port, telemetry.retryRequest, options),
    ...(options.mutationKey ? { mutationKey: options.mutationKey } : {}),
    action: options.action,
    trackIdOf: (trackId: TrackId) => trackId,
  };
}
