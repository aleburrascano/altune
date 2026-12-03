import type { TracksApi } from '@shared/apiClient';
import { toAcquisitionFailure } from '@features/acquisition/adapters/http/mapping';
import type { AcquisitionPort } from '@features/acquisition/ports/ports';

interface AcquisitionHttpDeps {
  tracks: Pick<TracksApi, 'retryAcquisition'>;
}

export function createHttpAcquisitionPort({ tracks }: AcquisitionHttpDeps): AcquisitionPort {
  const { retryAcquisition } = tracks;
  return {
    retryAcquisition: async (trackId) => {
      try {
        await retryAcquisition(trackId);
      } catch (error) {
        throw toAcquisitionFailure(error);
      }
    },
  };
}
