import { refusalOf } from '@features/download/core/retry';
import type { AcquisitionFacts, ReportedStatus } from '@features/download/core/statusReport';
import type { AcquisitionPort } from '@features/download/ports/downloadPorts';
import type { ApiClient } from '@shared/apiClient';
import { fieldsOf, numberOrNull, oneOf, route, textOrNull } from '@shared/apiClient';

const STATUSES: readonly ReportedStatus[] = ['pending', 'ready', 'failed', 'unknown'];

function parseFacts(value: unknown): AcquisitionFacts | null {
  if (value === undefined || value === null) return null;
  const at = 'status.server_facts';
  const fields = fieldsOf(value, at);
  function ms(key: string): number | null {
    return numberOrNull(fields[key], `${at}.${key}`);
  }
  return {
    queueWaitMs: ms('queue_wait_ms'),
    searchMs: ms('search_ms'),
    selectMs: ms('select_ms'),
    downloadMs: ms('download_ms'),
    verifyMs: ms('verify_ms'),
    tagMs: ms('tag_ms'),
    storeMs: ms('store_ms'),
    updateTrackMs: ms('update_track_ms'),
  };
}

export function createHttpAcquisitionPort(client: ApiClient): AcquisitionPort {
  return {
    retry: async (trackId) => {
      try {
        await client.send('POST', route('/v1/tracks/{trackId}/retry', { trackId }));
        return { kind: 'started' };
      } catch (error) {
        return { kind: 'refused', refusal: refusalOf(error) };
      }
    },
    status: async (trackId) => {
      const fields = fieldsOf(
        await client.get(route('/v1/tracks/{trackId}/status', { trackId }), {}),
        'status',
      );
      return {
        status: oneOf(fields.acquisition_status, STATUSES, 'unknown'),
        failureReason: textOrNull(fields.failure_reason, 'status.failure_reason'),
        facts: parseFacts(fields.server_facts),
      };
    },
  };
}
