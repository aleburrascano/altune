import { describe, expect, it } from 'vitest';
import { DISCOVERY_TYPES, OPERATIONAL_TYPES } from '@shared/telemetry/core/events';
import type { ClientEventType } from '@shared/telemetry/core/events';
import {
  BATCH_SIZE,
  FLUSH_DELAY_MS,
  MAX_DIAGNOSTIC_ENTRIES,
  MAX_ENTRIES,
  capOutbox,
  dedupeById,
  isOwnedBy,
  keepForOwner,
  nextBatch,
} from '@shared/telemetry/core/outbox';
import type { OutboxEntry } from '@shared/telemetry/core/outbox';
import {
  fieldsAt,
  listAt,
  load,
  namedCases,
  numberAt,
  textAt,
  textOrNullAt,
  textsAt,
} from '@shared/telemetry/__tests__/sharedCases';
import type { Fields } from '@shared/telemetry/__tests__/sharedCases';

const OCCURRED_AT = '2026-12-10T08:00:00.000Z';

function typeOf(text: string): ClientEventType {
  const found = [...DISCOVERY_TYPES, ...OPERATIONAL_TYPES].find((type) => type === text);
  if (found === undefined) throw new Error(`unknown event type ${text}`);
  return found;
}

function entryOf(row: Fields): OutboxEntry {
  return {
    owner: textOrNullAt(row, 'owner'),
    event: {
      type: typeOf(row['type'] === undefined ? 'screen_view' : textAt(row, 'type')),
      event_id: textAt(row, 'id'),
      client_occurred_at: OCCURRED_AT,
    },
  };
}

function idsOf(entries: readonly OutboxEntry[]): string[] {
  return entries.map((entry) => entry.event.event_id);
}

interface EntryShape {
  readonly id: string;
  readonly type: string;
}

function shapeOf(entries: readonly OutboxEntry[]): EntryShape[] {
  return entries.map((entry) => ({ id: entry.event.event_id, type: entry.event.type }));
}

function plainEntry(row: Fields): OutboxEntry {
  return entryOf({ ...row, owner: null });
}

describe('the outbox limits: the cases shared with the Swift app', () => {
  it('match the constants', () => {
    const limits = fieldsAt(load('outbox.json'), 'limits');
    expect(MAX_ENTRIES).toBe(numberAt(limits, 'maxEntries'));
    expect(MAX_DIAGNOSTIC_ENTRIES).toBe(numberAt(limits, 'maxDiagnosticEntries'));
    expect(BATCH_SIZE).toBe(numberAt(limits, 'batchSize'));
    expect(FLUSH_DELAY_MS).toBe(numberAt(limits, 'flushDelayMs'));
  });
});

describe('capOutbox: the cases shared with the Swift app', () => {
  it.each(namedCases('outbox.json', 'cap'))('%s', (_name, row) => {
    const entries = listAt(row, 'entries').map(plainEntry);
    const kept = capOutbox(entries, numberAt(row, 'max'), numberAt(row, 'maxDiagnostic'));
    expect(idsOf(kept)).toEqual(textsAt(row, 'expectKept'));
  });
});

describe('dedupeById: the cases shared with the Swift app', () => {
  it.each(namedCases('outbox.json', 'dedupe'))('%s', (_name, row) => {
    const entries = listAt(row, 'entries').map(plainEntry);
    const expected = listAt(row, 'expect').map((item) => ({
      id: textAt(item, 'id'),
      type: textAt(item, 'type'),
    }));
    expect(shapeOf(dedupeById(entries))).toEqual(expected);
  });
});

describe('nextBatch: the cases shared with the Swift app', () => {
  it.each(namedCases('outbox.json', 'batch'))('%s', (_name, row) => {
    const queue = textsAt(row, 'queue').map((id) => plainEntry({ id }));
    const attempted = new Set(textsAt(row, 'attempted'));
    expect(idsOf(nextBatch(queue, attempted, numberAt(row, 'size')))).toEqual(
      textsAt(row, 'expect'),
    );
  });
});

describe('who owns an entry: the cases shared with the Swift app', () => {
  it.each(namedCases('outbox.json', 'owner'))('%s', (_name, row) => {
    const owner = textOrNullAt(row, 'owner');
    const entries = listAt(row, 'entries').map(entryOf);
    expect(idsOf(entries.filter((entry) => isOwnedBy(entry, owner)))).toEqual(
      textsAt(row, 'expectSendable'),
    );
    expect(idsOf(keepForOwner(entries, owner))).toEqual(textsAt(row, 'expectKeptAfterSwitch'));
  });
});
