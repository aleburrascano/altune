import type { EventCache } from '@shared/events/core/eventCache';
import {
  type EventEffects,
  type ServerEventHandlers,
  isServerEventType,
  type ServerEventType,
} from '@shared/events/core/serverEventTypes';
import type { ServerEvent } from '@shared/events/core/sseFrames';
import { acquisitionHandlers } from '@shared/events/shell/acquisitionEvents';
import { PLAYLIST_HANDLERS } from '@shared/events/shell/playlistEvents';
import { RESYNC_HANDLERS } from '@shared/events/shell/resyncEvents';
import type { TrackCache } from '@shared/events/shell/trackCachePatch';

export function applyServerEvent(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
  trackCache: TrackCache,
): boolean {
  if (!isServerEventType(event.type)) return false;
  const handlers: ServerEventHandlers<ServerEventType> = {
    ...RESYNC_HANDLERS,
    ...acquisitionHandlers(effects, trackCache),
    ...PLAYLIST_HANDLERS,
  };
  handlers[event.type](cache, event);
  return true;
}
