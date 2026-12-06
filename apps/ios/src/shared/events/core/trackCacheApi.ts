import type { AcquisitionTransition, TrackFields, TrackId, TrackResponse } from '@shared/catalog';
import type { CacheKey, EventCache } from '@shared/events/core/eventCache';
import type { TrackCacheShape } from '@shared/events/core/trackCacheShapes';

export type TrackPatch = Partial<TrackFields> &
  (
    | AcquisitionTransition
    | { acquisition_status?: never; failure_reason?: never; failure_message?: never }
  );

export interface TrackCachePlacement {
  readonly queryKey: CacheKey;
  readonly shape: TrackCacheShape;
  readonly pageIndex: number;
  readonly indices: readonly number[];
  readonly track: TrackResponse;
}

export interface TrackCache {
  getTrackFromCaches(cache: EventCache, trackId: TrackId): TrackResponse | undefined;
  upsertTrackInCaches(cache: EventCache, track: TrackResponse): void;
  replaceTrackInCaches(cache: EventCache, optimisticId: TrackId, real: TrackResponse): void;
  removeTrackFromCaches(cache: EventCache, trackId: TrackId): void;
  captureTrackPlacements(cache: EventCache, trackId: TrackId): TrackCachePlacement[];
  restoreTrackPlacements(cache: EventCache, placements: readonly TrackCachePlacement[]): void;
  patchTrackInCaches(cache: EventCache, trackId: TrackId, patch: TrackPatch): void;
  scheduleTrackPatch(cache: EventCache, trackId: TrackId, patch: TrackPatch): void;
}
