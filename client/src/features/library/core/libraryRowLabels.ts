import type { DownloadPhase } from '@shared/acquisition';
import { phaseLabel } from '@shared/acquisition';
import type { PinnedStatus } from '@features/library/core/offlineTypes';

import { pinnedStatusDisplay } from '@features/library/core/pinnedStatusDisplay';
import type { AcquisitionStatus, TrackResponse } from '@shared/catalog';
import { isFailed, isPending } from '@shared/catalog';

export function albumSuffix(album: string | null): string {
  return album != null ? ` · ${album}` : '';
}

export function libraryRowAccessibilityLabel({
  track,
  retrying,
  canRetry,
  pinned,
}: {
  track: TrackResponse;
  retrying: boolean;
  canRetry: boolean;
  pinned: PinnedStatus | undefined;
}): string {
  const pendingLabel = isPending(track.acquisition_status) ? ', pending' : '';
  const failedLabel = isFailed(track.acquisition_status) ? ', failed' : '';
  const retryLabel = retrying ? ', retrying' : canRetry ? ', retry available' : '';
  const offlineLabel = pinnedStatusDisplay(pinned).a11ySuffix;
  return `${track.title} by ${track.artist}${albumSuffix(track.album)}${pendingLabel}${failedLabel}${retryLabel}${offlineLabel}`;
}

export function acquisitionProgressLabel(
  phase: DownloadPhase | undefined,
  status: AcquisitionStatus,
): string | null {
  if (phase != null && phase !== 'failed') return phaseLabel(phase);
  if (isPending(status)) return 'Pending';
  return null;
}
