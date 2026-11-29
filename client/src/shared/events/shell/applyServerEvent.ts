import type { EventCache } from '@shared/events/core/eventCache';
import {
  NO_EFFECTS,
  type EventEffects,
  type ServerEventHandlers,
  isServerEventType,
  type ServerEventType,
} from '@shared/events/core/serverEventTypes';
import type { ServerEvent } from '@shared/events/core/sseFrames';
import { acquisitionHandlers } from '@shared/events/shell/acquisitionEvents';
import { PLAYLIST_HANDLERS } from '@shared/events/shell/playlistEvents';
import { RESYNC_HANDLERS } from '@shared/events/shell/resyncEvents';

export function applyServerEvent(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects = NO_EFFECTS,
): boolean {
  if (!isServerEventType(event.type)) return false;
  const handlers: ServerEventHandlers<ServerEventType> = {
    ...RESYNC_HANDLERS,
    ...acquisitionHandlers(effects),
    ...PLAYLIST_HANDLERS,
  };
  handlers[event.type](cache, event);
  return true;
}
