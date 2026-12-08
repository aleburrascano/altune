import { useEffect, useRef } from 'react';
import { isCancelledError } from '@tanstack/react-query';

import { ApiError, correlationIdOf } from '@shared/failure';
import type { JsonObject } from '@shared/files';

import { useRecordEvent } from '@shared/telemetry';
import { useReportedFailures } from '@features/search/view/DiscoveryProvider';

export type QueryFailureSource =
  | 'search'
  | 'unreleased_search'
  | 'suggest'
  | 'history'
  | 'record_history'
  | 'clear_history';

interface SearchFailedPayload extends JsonObject {
  source: QueryFailureSource;
  status?: number;
  correlationId?: string;
}

function searchFailedPayload(error: Error, source: QueryFailureSource): SearchFailedPayload {
  const payload: SearchFailedPayload = { source };
  if (error instanceof ApiError) payload.status = error.status;
  const correlationId = correlationIdOf(error);
  if (correlationId !== undefined) payload.correlationId = correlationId;
  return payload;
}

export function useReportQueryFailure(error: Error | null, source: QueryFailureSource): void {
  const reported = useReportedFailures();
  const recordEvent = useRecordEvent();
  const recordRef = useRef(recordEvent);

  useEffect(() => {
    recordRef.current = recordEvent;
  });

  useEffect(() => {
    if (error === null || isCancelledError(error) || reported.has(error)) return;
    reported.add(error);
    recordRef.current.mutate({
      type: 'search_failed',
      payload: searchFailedPayload(error, source),
    });
  }, [error, source, reported]);
}
