import { useSyncExternalStore } from 'react';

import type { TrackId, TrackStatus } from '@shared/catalog';
import type { DetailAcquisition } from '@features/search/core/acquisitionSlot';
import { useDetailAcquisition } from '@features/search/view/detail/Provider';

import { ownedFromTrackInfo, ownedTrack, type OwnedTrack } from '@features/search/core/ownedTrack';
import type { TrackExtras } from '@features/search/core/trackExtras';

type IdentityKey = string | null | undefined;

export function useOwnedTrack(te: TrackExtras, identityKey?: IdentityKey): OwnedTrack | null {
  return useResolvedOwnedTrack(ownedFromTrackInfo(te), identityKey);
}

interface LiveStatusFields {
  acquisitionStatus: TrackStatus['acquisitionStatus'];
  failureMessage: TrackStatus['failureMessage'];
  retryable?: boolean;
}

function ownedFromLiveStatus(
  stamped: OwnedTrack | null,
  trackId: TrackId | null,
  live: TrackStatus | undefined,
): OwnedTrack | null {
  if (trackId === null) return null;
  if (!live) return stamped;
  const { acquisitionStatus, failureMessage, retryable }: LiveStatusFields = live;
  return ownedTrack(trackId, acquisitionStatus, failureMessage, retryable);
}

export function useResolvedOwnedTrack(
  stamped: OwnedTrack | null,
  identityKey?: IdentityKey,
): OwnedTrack | null {
  const acquisition = useDetailAcquisition();
  const linkedId = useSyncExternalStore(acquisition.subscribeStatuses, () =>
    acquisition.trackIdAtCallTime(identityKey ?? null),
  );
  const trackId = stamped?.trackId ?? linkedId ?? null;
  const live = useSyncExternalStore(acquisition.subscribeStatuses, () =>
    acquisition.statusAtCallTime(trackId),
  );
  return ownedFromLiveStatus(stamped, trackId, live);
}

export function resolveOwnedTrackAtActionTime(
  acquisition: DetailAcquisition,
  stamped: OwnedTrack | null,
  identityKey?: IdentityKey,
): OwnedTrack | null {
  const linkedId = acquisition.trackIdAtCallTime(identityKey ?? null);
  const trackId = stamped?.trackId ?? linkedId ?? null;
  const live = acquisition.statusAtCallTime(trackId);
  return ownedFromLiveStatus(stamped, trackId, live);
}
