import { useSyncExternalStore } from 'react';

import { trackIdentityKey, type TrackId, type TrackStatus } from '@shared/catalog';
import type { DetailAcquisition } from '@features/search/core/acquisitionSlot';
import { useDetailAcquisition } from '@features/search/view/DetailProvider';

import { ownedFromTrackInfo, ownedTrack, type OwnedTrack } from '@features/search/core/ownedTrack';
import type { TrackExtras } from '@features/search/core/trackExtras';

export interface TrackIdentity {
  title: string;
  artist: string | null;
}

export function useOwnedTrack(te: TrackExtras, identity?: TrackIdentity): OwnedTrack | null {
  return useResolvedOwnedTrack(ownedFromTrackInfo(te), identity);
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

function identityKeyOf(identity: TrackIdentity | undefined): string | null {
  if (identity?.artist == null) return null;
  return trackIdentityKey(identity.title, identity.artist);
}

export function useResolvedOwnedTrack(
  stamped: OwnedTrack | null,
  identity?: TrackIdentity,
): OwnedTrack | null {
  const acquisition = useDetailAcquisition();
  const identityKey = identityKeyOf(identity);
  const linkedId = useSyncExternalStore(acquisition.subscribeStatuses, () =>
    acquisition.trackIdAtCallTime(identityKey),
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
  identity?: TrackIdentity,
): OwnedTrack | null {
  const linkedId = acquisition.trackIdAtCallTime(identityKeyOf(identity));
  const trackId = stamped?.trackId ?? linkedId ?? null;
  const live = acquisition.statusAtCallTime(trackId);
  return ownedFromLiveStatus(stamped, trackId, live);
}
