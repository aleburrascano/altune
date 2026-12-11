import { describe, expect, it } from 'vitest';
import {
  EVENT_TYPES,
  eventPath,
  screenViewEvent,
  toWire,
  withSession,
} from '@shared/telemetry/core/events';
import type { ClientEvent, ClientEventType } from '@shared/telemetry/core/events';
import { makeSessionId, sessionRotates } from '@shared/telemetry/core/session';
import {
  catalogEvents,
  fieldsAt,
  flagAt,
  load,
  namedCases,
  numberAt,
  resolveRepeats,
  textAt,
} from '@shared/telemetry/__tests__/sharedCases';

const EARLY = 1_000;
const LATE = 2_000;
const LOW = 0.25;
const HIGH = 0.75;

function typeOf(text: string): ClientEventType {
  const found = EVENT_TYPES.find((type) => type === text);
  if (found === undefined) throw new Error(`unknown event type ${text}`);
  return found;
}

describe('the event types and their routes: the event catalog', () => {
  const paths = fieldsAt(load('events.json'), 'paths');
  const events = catalogEvents();

  it('has every event of the catalog', () => {
    expect([...EVENT_TYPES]).toEqual(events.map((event) => textAt(event, 'name')));
  });

  it('sends each event to the path of its channel', () => {
    for (const event of events) {
      const channel = textAt(event, 'channel');
      expect(eventPath(typeOf(textAt(event, 'name')))).toBe(textAt(paths, channel));
    }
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
    expect(wire).toEqual(row['expect']);
  });
});

describe('screenViewEvent: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'screenView'))('%s', (_name, row) => {
    expect(screenViewEvent(textAt(row, 'route'))).toEqual(row['expect']);
    expect(resolveRepeats(row['expect'])).toEqual(row['expect']);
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
