export const DISCOVERY_TYPES = [
  'results_shown',
  'result_clicked',
  'play',
  'skip',
  'completed',
  'library_add',
  'wrong_album',
  'search_failed',
  'search_degraded',
] as const;

export const OPERATIONAL_TYPES = [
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
] as const;

export type DiscoveryEventType = (typeof DISCOVERY_TYPES)[number];
export type OperationalEventType = (typeof OPERATIONAL_TYPES)[number];
export type ClientEventType = DiscoveryEventType | OperationalEventType;

export type Scalar = string | number | boolean | null;

export type Row = Readonly<Record<string, Scalar>>;

export type PayloadValue = Scalar | Row | readonly Scalar[] | readonly Row[];

export type EventPayload = Readonly<Record<string, PayloadValue>>;

export interface ClientEvent {
  readonly type: ClientEventType;
  readonly search_id?: string;
  readonly correlation_id?: string;
  readonly payload?: EventPayload;
}

export interface Envelope {
  readonly event_id: string;
  readonly client_occurred_at: string;
}

export type WireEvent = ClientEvent & Envelope;

const DISCOVERY_PATH = '/v1/discovery/events';
const TELEMETRY_PATH = '/v1/telemetry/events';

const OPERATIONAL: ReadonlySet<ClientEventType> = new Set(OPERATIONAL_TYPES);

function isOperational(type: ClientEventType): boolean {
  return OPERATIONAL.has(type);
}

export function eventPath(type: ClientEventType): string {
  return isOperational(type) ? TELEMETRY_PATH : DISCOVERY_PATH;
}

function withoutCorrelationId(payload: EventPayload): EventPayload {
  return Object.fromEntries(Object.entries(payload).filter(([key]) => key !== 'correlation_id'));
}

function withTopLevelCorrelationId(event: ClientEvent): ClientEvent {
  const inner = event.payload?.['correlation_id'];
  if (event.payload === undefined || typeof inner !== 'string' || inner === '') return event;
  return {
    ...event,
    correlation_id: event.correlation_id ?? inner,
    payload: withoutCorrelationId(event.payload),
  };
}

export function withSession(event: ClientEvent, sessionId: string): ClientEvent {
  return { ...event, payload: { ...event.payload, session_id: sessionId } };
}

export function toWire(event: ClientEvent, envelope: Envelope): WireEvent {
  const lifted = isOperational(event.type) ? withTopLevelCorrelationId(event) : event;
  return { ...lifted, ...envelope };
}

export function screenViewEvent(route: string): ClientEvent {
  return { type: 'screen_view', payload: { route } };
}
