import { refusalOf } from '@features/download/core/retry';
import type { AcquisitionPort } from '@features/download/ports/downloadPorts';
import type { ApiClient } from '@shared/apiClient';
import { route } from '@shared/apiClient';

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
  };
}
