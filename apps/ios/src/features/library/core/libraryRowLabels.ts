import type { PinnedStatus } from '@features/library/core/offlineTypes';

import { pinnedStatusDisplay } from '@features/library/core/pinnedStatusDisplay';
import type { AcquisitionStatus, TrackResponse } from '@shared/catalog';
import { isFailed, isPending } from '@shared/catalog';

export function albumSuffix(album: string | null): string {
  return album != null ? ` · ${album}` : '';
}

interface RowLabelInput {
  track: TrackResponse;
  retrying: boolean;
  canRetry: boolean;
  pinned: PinnedStatus | undefined;
}

function retryLabelFor({ retrying, canRetry }: RowLabelInput): string {
  if (retrying) return ', retrying';
  return canRetry ? ', retry available' : '';
}

export function libraryRowAccessibilityLabel(input: RowLabelInput): string {
  const { track, pinned } = input;
  const pendingLabel = isPending(track.acquisition_status) ? ', pending' : '';
  const failedLabel = isFailed(track.acquisition_status) ? ', failed' : '';
  const retryLabel = retryLabelFor(input);
  const offlineLabel = pinnedStatusDisplay(pinned).a11ySuffix;
  return `${track.title} by ${track.artist}${albumSuffix(track.album)}${pendingLabel}${failedLabel}${retryLabel}${offlineLabel}`;
}

export function acquisitionProgressLabel(
  phaseLabel: string | undefined,
  status: AcquisitionStatus,
): string | null {
  if (phaseLabel !== undefined) return phaseLabel;
  if (isPending(status)) return 'Pending';
  return null;
}
