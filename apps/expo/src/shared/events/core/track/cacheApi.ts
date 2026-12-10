import type {
  AcquisitionTransition,
  TrackAcquisition,
  TrackFields,
  TrackId,
  TrackResponse,
} from '@shared/catalog';
import type { CacheKey, EventCache } from '@shared/events/core/eventCache';
import type { TrackCacheShape } from '@shared/events/core/track/cacheShapes';

export type TrackPatch = Partial<TrackFields> &
  (AcquisitionTransition | { readonly [K in keyof TrackAcquisition]?: never });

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
