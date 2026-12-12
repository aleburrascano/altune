import type {
  DiscoveryEvent,
  EventEnvelope,
  EventPayload,
} from '@shared/telemetry/core/discoveryEvent';
import type { Loose, WireSchemas } from '@shared/wire';

const OPERATIONAL_EVENT_TYPES = [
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
  'signin_submitted',
  'session_established',
  'oauth_started',
  'oauth_returned',
  'oauth_finished',
  'signup_submitted',
  'signup_result',
  'mail_request_sent',
  'mail_handoff_reported',
  'recover_submitted',
  'check_email_notice_shown',
  'auth_link_opened',
  'link_outcome_shown',
  'password_submitted',
  'password_updated',
  'others_revoke_finished',
  'app_opened',
  'session_resolved',
  'refresh_started',
  'refresh_done',
  'refresh_failed',
  'session_state',
  'signout_confirmed',
  'signed_out_screen_shown',
  'signout_finished',
  'animation_sampled',
  'app_backgrounded',
  'app_foregrounded',
  'app_usable',
  'audio_audible',
  'first_frame',
  'foreground_hour_counted',
  'nav_tapped',
  'page_hidden',
  'play_requested',
  'process_started',
  'queue_restored',
  'screen_content_visible',
  'session_ended',
  'session_started',
  'track_ended',
  'track_left',
  'user_day_ended',
  'save_ready',
  'save_finished',
  'save_state_shown',
  'storage_shown',
  'saved_list_shown',
  'saved_verified',
] as const;

export type OperationalEventType = (typeof OPERATIONAL_EVENT_TYPES)[number];

export type OperationalEvent = EventEnvelope &
  Loose<Pick<WireSchemas['ClientEventRequest'], 'correlation_id'>> & {
    readonly type: OperationalEventType;
    readonly payload?: EventPayload;
  };

export type ClientEvent = DiscoveryEvent | OperationalEvent;

export type ClientEventType = ClientEvent['type'];

const OPERATIONAL_TYPES: ReadonlySet<ClientEventType> = new Set<OperationalEventType>(
  OPERATIONAL_EVENT_TYPES,
);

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
