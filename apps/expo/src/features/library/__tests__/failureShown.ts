import { createShowFailure, platformDialogs } from '@shared/ui';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';
import { testTelemetry } from '@testing/test/services';
import { parseJson, recordedRequests } from '@testing/typedDoubles';
const { __http } = require('@testing/doubles/fetch.js');

const NO_CONTENT = 204;

interface LoggedRequest {
  method: string;
  path: string;
  body: string;
}
interface RecordedEvent {
  type: string;
  payload: { surface?: string };
}

export const reportedFailure = createShowFailure({
  telemetry: testTelemetry,
  dialogs: platformDialogs,
});

export function acceptTelemetry(): void {
  __http.reply(EVENT_ROUTES, { status: NO_CONTENT });
}

function isTelemetryPost(request: LoggedRequest): boolean {
  return request.method === 'POST' && isEventPath(request.path);
}

export function shownFailureSurfaces(): string[] {
  return recordedRequests<LoggedRequest>()
    .filter(isTelemetryPost)
    .map((request) => parseJson<RecordedEvent>(request.body))
    .filter((event) => event.type === 'failure_shown')
    .map((event) => String(event.payload.surface));
}
