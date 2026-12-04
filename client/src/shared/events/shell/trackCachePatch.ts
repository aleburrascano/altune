import type { TrackId, TrackResponse } from '@shared/catalog';

import type { CacheKey, EventCache } from '@shared/events/core/eventCache';
import {
  pagedAccessor,
  RESIZE_POLICY,
  TRACK_CACHE_FAMILIES,
  TRACK_CACHE_FAMILY_LIST,
  TRACK_SHAPES,
  type MapItems,
  type TrackCacheValue,
  type TrackCacheFamily,
  type TrackCacheShape,
  type TrackPages,
} from '@shared/events/core/trackCacheShapes';
import { upsertIntoPages } from '@shared/events/core/trackUpsert';
import {
  createTrackPatcher,
  withPatch,
  type TrackPatch,
  type TrackPatcher,
} from '@shared/events/shell/trackPatchBatch';
import { writeFamily } from '@shared/events/shell/writeFamily';

function getTrackFromCaches(
  patcher: TrackPatcher,
  cache: EventCache,
  trackId: TrackId,
): TrackResponse | undefined {
  const cached = TRACK_CACHE_FAMILY_LIST.flatMap((family) =>
    cache
      .getQueriesData<TrackCacheValue>({ queryKey: family.prefix })
      .flatMap(([, data]) => TRACK_SHAPES[family.shape].items(data)),
  );
  const found = cached.find((t) => t.id === trackId);
  return found ? withPatch(found, patcher.pendingFor(cache, trackId)) : undefined;
}

function upsertTrackInCaches(patcher: TrackPatcher, cache: EventCache, track: TrackResponse): void {
  patcher.flush();
  cache.setQueriesData<TrackPages>({ queryKey: TRACK_CACHE_FAMILIES.pagedLibrary.prefix }, (prev) =>
    upsertIntoPages(prev, track),
  );
}

function replaceTrackInCaches(
  patcher: TrackPatcher,
  cache: EventCache,
  optimisticId: TrackId,
  real: TrackResponse,
): void {
  patcher.flush();
  cache.setQueriesData<TrackPages>({ queryKey: TRACK_CACHE_FAMILIES.pagedLibrary.prefix }, (prev) =>
    pagedAccessor.write(
      prev,
      (items) => dedupById(items.map((t) => (t.id === optimisticId ? real : t))),
      RESIZE_POLICY,
    ),
  );
}

function dedupById(items: readonly TrackResponse[]): TrackResponse[] {
  const seen = new Set<string>();
  return items.filter((t) => (seen.has(t.id) ? false : (seen.add(t.id), true)));
}

function removeTrackFromCaches(patcher: TrackPatcher, cache: EventCache, trackId: TrackId): void {
  patcher.flush();
  const drop: MapItems = (items) => items.filter((t) => t.id !== trackId);
  for (const family of TRACK_CACHE_FAMILY_LIST) {
    writeFamily(cache, family, { queryKey: family.prefix }, drop, RESIZE_POLICY);
  }
}

export interface TrackCachePlacement {
  readonly queryKey: CacheKey;
  readonly shape: TrackCacheShape;
  readonly pageIndex: number;
  readonly indices: readonly number[];
  readonly track: TrackResponse;
}

function indicesOf(items: readonly TrackResponse[], trackId: TrackId): number[] {
  const out: number[] = [];
  items.forEach((t, i) => {
    if (t.id === trackId) out.push(i);
  });
  return out;
}

interface TrackList {
  readonly queryKey: CacheKey;
  readonly shape: TrackCacheShape;
  readonly pageIndex: number;
  readonly items: readonly TrackResponse[];
}

function pagedLists(queryKey: CacheKey, cached: TrackPages): TrackList[] {
  return cached.pages.map((page, pageIndex) => ({
    queryKey,
    shape: 'paged',
    pageIndex,
    items: page.items,
  }));
}

function listsOf(queryKey: CacheKey, shape: TrackCacheShape, cached: TrackCacheValue): TrackList[] {
  if (shape === 'paged' && 'pages' in cached) return pagedLists(queryKey, cached);
  return [{ queryKey, shape, pageIndex: 0, items: TRACK_SHAPES[shape].items(cached) }];
}

function listsInFamily(cache: EventCache, family: TrackCacheFamily): TrackList[] {
  const lists: TrackList[] = [];
  for (const [queryKey, cached] of cache.getQueriesData<TrackCacheValue>({
    queryKey: family.prefix,
  })) {
    if (cached) lists.push(...listsOf(queryKey, family.shape, cached));
  }
  return lists;
}

function placementIn(list: TrackList, trackId: TrackId): TrackCachePlacement | undefined {
  const indices = indicesOf(list.items, trackId);
  const track = list.items[indices[0] ?? -1];
  const { queryKey, shape, pageIndex } = list;
  return track ? { queryKey, shape, pageIndex, indices, track } : undefined;
}

function placementsInFamily(
  cache: EventCache,
  family: TrackCacheFamily,
  trackId: TrackId,
): TrackCachePlacement[] {
  return listsInFamily(cache, family)
    .map((list) => placementIn(list, trackId))
    .filter((placement): placement is TrackCachePlacement => placement !== undefined);
}

function captureTrackPlacements(
  patcher: TrackPatcher,
  cache: EventCache,
  trackId: TrackId,
): TrackCachePlacement[] {
  patcher.flush();
  return TRACK_CACHE_FAMILY_LIST.flatMap((family) => placementsInFamily(cache, family, trackId));
}

function reinsert(
  items: readonly TrackResponse[],
  placement: TrackCachePlacement,
): TrackResponse[] {
  const next = [...items];
  for (const index of placement.indices) {
    next.splice(Math.min(index, next.length), 0, placement.track);
  }
  return next;
}

function reinsertOnPage(placement: TrackCachePlacement): MapItems {
  return (items, pageIndex) =>
    pageIndex === placement.pageIndex ? reinsert(items, placement) : items;
}

function holdsTrack(placement: TrackCachePlacement, prev: TrackCacheValue | undefined): boolean {
  return TRACK_SHAPES[placement.shape].items(prev).some((t) => t.id === placement.track.id);
}

function restoreOne(cache: EventCache, placement: TrackCachePlacement): void {
  const accessor = TRACK_SHAPES[placement.shape];
  cache.setQueryData<TrackCacheValue>(placement.queryKey, (prev) =>
    holdsTrack(placement, prev)
      ? prev
      : accessor.write(prev, reinsertOnPage(placement), RESIZE_POLICY),
  );
}

function restoreTrackPlacements(
  patcher: TrackPatcher,
  cache: EventCache,
  placements: readonly TrackCachePlacement[],
): void {
  patcher.flush();
  for (const placement of placements) restoreOne(cache, placement);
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

export function createTrackCache(): TrackCache {
  const patcher = createTrackPatcher();
  return {
    getTrackFromCaches: (cache, trackId) => getTrackFromCaches(patcher, cache, trackId),
    upsertTrackInCaches: (cache, track) => upsertTrackInCaches(patcher, cache, track),
    replaceTrackInCaches: (cache, optimisticId, real) =>
      replaceTrackInCaches(patcher, cache, optimisticId, real),
    removeTrackFromCaches: (cache, trackId) => removeTrackFromCaches(patcher, cache, trackId),
    captureTrackPlacements: (cache, trackId) => captureTrackPlacements(patcher, cache, trackId),
    restoreTrackPlacements: (cache, placements) =>
      restoreTrackPlacements(patcher, cache, placements),
    patchTrackInCaches: patcher.patchNow,
    scheduleTrackPatch: patcher.schedule,
  };
}
