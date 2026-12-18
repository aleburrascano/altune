import { strings } from '@generated/strings';

export type AcquisitionStatus = 'pending' | 'ready' | 'failed' | 'unknown';

export function acquisitionStatusText(status: AcquisitionStatus): string {
  switch (status) {
    case 'pending':
      return strings.library.track.pending.status;
    case 'failed':
      return strings.library.track.failed.status;
    case 'ready':
    case 'unknown':
      return strings.library.track.ready.status;
  }
}
