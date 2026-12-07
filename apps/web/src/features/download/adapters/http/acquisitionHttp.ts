import type { ApiClient } from '@shared/apiClient';
import { refusalOf } from '@features/download/core/retry';
import type { AcquisitionPort } from '@features/download/ports/downloadPorts';

export function createHttpAcquisitionPort(client: ApiClient): AcquisitionPort {
  return {
    retry: async (trackId) => {
      try {
        await client.send('POST', `/v1/tracks/${encodeURIComponent(trackId)}/retry`);
        return { kind: 'started' };
      } catch (error) {
        return { kind: 'refused', refusal: refusalOf(error) };
      }
    },
  };
}
