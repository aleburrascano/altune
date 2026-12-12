import type {
  DiscoveryEvent,
  EventEnvelope,
  EventPayload,
} from '@shared/telemetry/core/discoveryEvent';
import type { Loose, WireSchemas } from '@shared/wire';

export type OperationalEventType =
  | 'playback_health'
  | 'search_detail_health'
  | 'download_ui'
  | 'client_error'
  | 'user_action'
  | 'failure_shown'
  | 'sse_reconnect'
  | 'outbox_flush_failed'
  | 'download_failed'
  | 'screen_view'
  | 'play_start'
  | 'action_performed'
  | 'library_opened'
  | 'library_first_page_shown'
  | 'list_end_near'
  | 'next_page_shown'
  | 'track_row_shown'
  | 'playlist_change_requested'
  | 'playlist_change_finished'
  | 'selection_action_confirmed'
  | 'selection_action_finished'
  | 'track_save_requested'
  | 'track_playable'
  | 'acquire_finished'
  | 'retry_tapped'
  | 'download_bar_shows_track_name'
  | 'server_state_changed'
  | 'status_shown'
  | 'clear_history_confirmed'
  | 'history_clear_finished'
  | 'search_history_read'
  | 'backfill_tapped'
  | 'backfill_finished'
  | 'remove_downloads_confirmed'
  | 'remove_result_shown'
  | 'save_requested'
  | 'remove_requested'
  | 'remove_finished';

export type OperationalEvent = EventEnvelope &
  Loose<Pick<WireSchemas['ClientEventRequest'], 'correlation_id'>> & {
    readonly type: OperationalEventType;
    readonly payload?: EventPayload;
  };

export type ClientEvent = DiscoveryEvent | OperationalEvent;

export type ClientEventType = ClientEvent['type'];

const OPERATIONAL_TYPES: ReadonlySet<ClientEventType> = new Set<OperationalEventType>([
  'playback_health',
  'search_detail_health',
  'download_ui',
  'client_error',
  'user_action',
  'failure_shown',
  'sse_reconnect',
  'outbox_flush_failed',
  'download_failed',
  'screen_view',
  'play_start',
  'action_performed',
  'library_opened',
  'library_first_page_shown',
  'list_end_near',
  'next_page_shown',
  'track_row_shown',
  'playlist_change_requested',
  'playlist_change_finished',
  'selection_action_confirmed',
  'selection_action_finished',
  'track_save_requested',
  'track_playable',
  'acquire_finished',
  'retry_tapped',
  'download_bar_shows_track_name',
  'server_state_changed',
  'status_shown',
  'clear_history_confirmed',
  'history_clear_finished',
  'search_history_read',
  'backfill_tapped',
  'backfill_finished',
  'remove_downloads_confirmed',
  'remove_result_shown',
  'save_requested',
  'remove_requested',
  'remove_finished',
]);

const LEGACY_EVENT_TYPES: Readonly<Record<string, OperationalEventType>> = {
  detail_health: 'search_detail_health',
  acquisition_ui: 'download_ui',
};

export function currentEventType(type: unknown): unknown {
  if (typeof type !== 'string') return type;
  return Object.hasOwn(LEGACY_EVENT_TYPES, type) ? LEGACY_EVENT_TYPES[type] : type;
}

export function isOperationalEvent(event: ClientEvent): event is OperationalEvent {
  return OPERATIONAL_TYPES.has(event.type);
}

export function withTopLevelCorrelationId(event: OperationalEvent): OperationalEvent {
  if (event.payload === undefined) return event;
  const { correlation_id: fromPayload, ...payload } = event.payload;
  if (typeof fromPayload !== 'string' || fromPayload === '') return event;
  return { ...event, correlation_id: event.correlation_id ?? fromPayload, payload };
}
