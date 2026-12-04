import type { TrackId } from '@shared/catalog';

export interface AcquisitionPort {
  retryAcquisition: (trackId: TrackId) => Promise<void>;
}
