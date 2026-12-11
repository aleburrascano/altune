import type {
  BuiltEvent,
  ClientEvent,
  ClientEventType,
  EventPayload,
  ScreenName,
} from '@generated/events.generated';
import {
  buildScreenView,
  channelOf,
  idOf,
  routeOfScreen,
  sessionOf,
} from '@generated/events.generated';

export type {
  BuiltEvent,
  ClientEvent,
  ClientEventType,
  EventPayload,
  JourneyEnv,
  PayloadValue,
  Row,
  Scalar,
  ScreenName,
  SessionRequirement,
} from '@generated/events.generated';
export {
  EVENT_TYPES,
  SCREEN_ROUTE_PATTERNS,
  screenOfRoute,
  WEB_SCREEN_ROUTES,
} from '@generated/events.generated';

export interface Envelope {
  readonly event_id: string;
  readonly client_occurred_at: string;
}

export type WireEvent = ClientEvent & Envelope;

export function isOperational(type: ClientEventType): boolean {
  return channelOf(type) === 'operational';
}

export function isOpenEvent(event: ClientEvent, signedIn: boolean): boolean {
  const requirement = sessionOf(event);
  return requirement === 'none' || (requirement === 'either' && !signedIn);
}

function withoutCorrelationId(payload: EventPayload): EventPayload {
  return Object.fromEntries(Object.entries(payload).filter(([key]) => key !== 'correlation_id'));
}

function withTopLevelCorrelationId(event: ClientEvent): ClientEvent {
  const inner = event.payload?.correlation_id;
  if (event.payload === undefined || typeof inner !== 'string' || inner === '') return event;
  return {
    ...event,
    correlation_id: event.correlation_id ?? inner,
    payload: withoutCorrelationId(event.payload),
  };
}

export function withSession<E extends ClientEvent>(event: E, sessionId: string): E {
  return { ...event, payload: { ...event.payload, session_id: sessionId } };
}

export function toWire(event: ClientEvent, envelope: Envelope): WireEvent {
  const lifted = isOperational(event.type) ? withTopLevelCorrelationId(event) : event;
  return { ...lifted, ...envelope };
}

export function screenViewEvent(screen: ScreenName): BuiltEvent {
  return buildScreenView({ route: idOf('route', routeOfScreen(screen)), screen });
}
