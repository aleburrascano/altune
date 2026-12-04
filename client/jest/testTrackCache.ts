import {
  applyServerEvent as applyEventWith,
  createTrackCache,
  type EventCache,
  type EventEffects,
  type ServerEvent,
} from '@shared/events';

export const testTrackCache = createTrackCache();

export const {
  captureTrackPlacements,
  getTrackFromCaches,
  patchTrackInCaches,
  removeTrackFromCaches,
  replaceTrackInCaches,
  restoreTrackPlacements,
  scheduleTrackPatch,
  upsertTrackInCaches,
} = testTrackCache;

export function applyServerEvent(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
): boolean {
  return applyEventWith(cache, event, effects, testTrackCache);
}
