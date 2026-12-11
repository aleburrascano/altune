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
  | 'action_performed';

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
