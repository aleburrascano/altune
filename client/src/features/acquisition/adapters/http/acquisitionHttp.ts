import { retryAcquisition } from '@shared/apiClient';
import { toAcquisitionFailure } from '@features/acquisition/adapters/http/mapping';
import type { AcquisitionPort } from '@features/acquisition/ports/ports';

export const httpAcquisitionPort: AcquisitionPort = {
  retryAcquisition: async (trackId) => {
    try {
      await retryAcquisition(trackId);
    } catch (error) {
      throw toAcquisitionFailure(error);
    }
  },
};
