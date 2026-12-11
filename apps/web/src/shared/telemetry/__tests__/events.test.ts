import { buildScreenView } from '@generated/events.generated';
import {
  catalogEvents,
  fieldsAt,
  flagAt,
  namedCases,
  numberAt,
  resolveRepeats,
  textAt,
} from '@shared/telemetry/__tests__/sharedCases';
import type {
  BuiltEvent,
  ClientEvent,
  ClientEventType,
  ScreenName,
} from '@shared/telemetry/core/events';
import {
  EVENT_TYPES,
  isOpenEvent,
  screenOfRoute,
  screenViewEvent,
  toWire,
  WEB_SCREEN_ROUTES,
  withSession,
} from '@shared/telemetry/core/events';
import { makeSessionId, sessionRotates } from '@shared/telemetry/core/session';
import { describe, expect, expectTypeOf, it } from 'vitest';

const EARLY = 1_000;
const LATE = 2_000;
const LOW = 0.25;
const HIGH = 0.75;

function screenNamed(text: string): ScreenName {
  const found = WEB_SCREEN_ROUTES.map(screenOfRoute).find((name) => name === text);
  if (found === undefined) throw new Error(`unknown screen ${text}`);
  return found;
}

function typeOf(text: string): ClientEventType {
  const found = EVENT_TYPES.find((type) => type === text);
  if (found === undefined) throw new Error(`unknown event type ${text}`);
  return found;
}

describe('the event types: the event catalog', () => {
  it('has every event of the catalog', () => {
    expect([...EVENT_TYPES]).toEqual(catalogEvents().map((event) => textAt(event, 'name')));
  });
});

describe('which events go without a session: the cases shared with the Swift app', () => {
  it.each(namedCases('outbox.json', 'open'))('%s', (_name, row) => {
    const payload: Record<string, string> = {};
    if (typeof row.screen === 'string') payload.screen = row.screen;
    if (typeof row.area === 'string') payload.area = row.area;
    const event: ClientEvent = { type: typeOf(textAt(row, 'type')), payload };
    expect(isOpenEvent(event, flagAt(row, 'signedIn'))).toBe(flagAt(row, 'expectOpen'));
  });
});

describe('the request body of an event: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'wire'))('%s', (_name, row) => {
    const source = fieldsAt(row, 'event');
    const event: ClientEvent = { ...source, type: typeOf(textAt(source, 'type')) };
    const withId = withSession(event, textAt(row, 'sessionId'));
    const wire = toWire(withId, {
      event_id: textAt(row, 'eventId'),
      client_occurred_at: textAt(row, 'occurredAt'),
    });
    expect(wire).toEqual(row.expect);
  });
});

describe('what the outbox accepts: only what a generated builder returned', () => {
  it('refuses a plain event, and an event whose type was changed after it was built', () => {
    const built = buildScreenView();
    const retyped = { ...built, type: 'play_start' as const };
    expectTypeOf(built).toExtend<BuiltEvent>();
    expectTypeOf(retyped).not.toExtend<BuiltEvent>();
    expectTypeOf<ClientEvent>().not.toExtend<BuiltEvent>();
    expect(built.type).toBe('screen_view');
  });
});

describe('screenViewEvent: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'screenView'))('%s', (_name, row) => {
    expect(screenViewEvent(screenNamed(textAt(row, 'screen')))).toEqual(row.expect);
    expect(resolveRepeats(row.expect)).toEqual(row.expect);
  });
});

describe('when a session rotates: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'session'))('%s', (_name, row) => {
    expect(sessionRotates(numberAt(row, 'lastActivityMs'), numberAt(row, 'nowMs'))).toBe(
      flagAt(row, 'expectRotates'),
    );
  });
});

describe('makeSessionId', () => {
  it('differs by moment and by luck', () => {
    expect(makeSessionId(EARLY, LOW)).not.toBe(makeSessionId(LATE, LOW));
    expect(makeSessionId(EARLY, LOW)).not.toBe(makeSessionId(EARLY, HIGH));
  });
});
