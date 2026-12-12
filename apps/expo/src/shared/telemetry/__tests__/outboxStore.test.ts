import { fileSystemDouble } from '@testing/fakes/files/expoFileSystemDouble';

import {
  createOutboxStore,
  type DiscoveryEvent,
  type EventPayload,
  type OperationalEventType,
  type OutboxEntry,
  type OutboxStore,
} from '@shared/telemetry';
import { deviceFileStore, type FileStore, type StoredDirectory } from '@shared/files';
import { warn as logWarn } from '@shared/log';
import {
  createMemoryFileStore,
  type MemoryFileStore,
} from '@testing/fakes/files/inMemoryFileStore';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';

const OUTBOX_SCHEMA_VERSION = 1;
const ARBITRARY_NUMBER = 42;
const SECOND_NUMBER = 2;
const NESTED_ARRAY = [1, SECOND_NUMBER];

const __fs = fileSystemDouble;

const OUTBOX_FILE_URI = 'file:///document/telemetry/critical-outbox.json';

let outbox: OutboxStore;

function useFileStore(files: FileStore): void {
  outbox = createOutboxStore(files, { warn: logWarn });
}

beforeEach(() => {
  useFileStore(deviceFileStore);
});

function loadPersistedOutbox(): OutboxEntry[] {
  return outbox.load();
}

function persistOutbox(entries: readonly OutboxEntry[]): void {
  outbox.save(entries);
}

type EntryOverrides = Partial<
  Pick<OutboxEntry, 'event_id' | 'owner_user_id'> & Pick<DiscoveryEvent, 'type' | 'payload'>
>;

function operationalEntry(
  eventId: string,
  type: OperationalEventType,
  payload: EventPayload,
): OutboxEntry {
  return { type, event_id: eventId, client_occurred_at: '2026-07-31T00:00:00.000Z', payload };
}

function entry(overrides: EntryOverrides = {}): OutboxEntry {
  return {
    type: 'play',
    event_id: 'e1',
    client_occurred_at: '2026-07-31T00:00:00.000Z',
    ...overrides,
  };
}

function seed(raw: unknown): void {
  __fs.seedFile(OUTBOX_FILE_URI, JSON.stringify(raw));
}

describe('loadPersistedOutbox — entries queued under an old event type name', () => {
  it('keeps them and sends them under the current name, so an update loses no queued event', () => {
    seed({
      schemaVersion: OUTBOX_SCHEMA_VERSION,
      entries: [
        { ...entry({ event_id: 'e1' }), type: 'acquisition_ui' },
        { ...entry({ event_id: 'e2' }), type: 'detail_health' },
        { ...entry({ event_id: 'e3' }), type: 'download_ui' },
      ],
    });

    expect(loadPersistedOutbox().map((e) => [e.event_id, e.type])).toEqual([
      ['e1', 'download_ui'],
      ['e2', 'search_detail_health'],
      ['e3', 'download_ui'],
    ]);
  });
});

describe('persistOutbox / loadPersistedOutbox — round trip', () => {
  it('writes entries to disk and reads back exactly what was written', () => {
    const entries = [entry({ event_id: 'e1' }), entry({ event_id: 'e2', type: 'skip' })];

    persistOutbox(entries);

    expect(loadPersistedOutbox()).toEqual(entries);
  });

  it('round-trips a payload with nested objects, a null value, and unicode intact', () => {
    const entries = [
      entry({
        event_id: 'e1',
        payload: {
          nested: { deep: { value: 1 } },
          missing: null,
          label: 'a track named ünicode 山',
        },
      }),
    ];

    persistOutbox(entries);

    expect(loadPersistedOutbox()).toEqual(entries);
  });

  it('round-trips a large queue of 500 entries without losing or reordering any', () => {
    const entries = Array.from({ length: 500 }, (_, i) => entry({ event_id: `e${i}` }));

    persistOutbox(entries);

    expect(loadPersistedOutbox()).toEqual(entries);
  });

  it('draining the queue to empty deletes the file rather than leaving a stale one behind', () => {
    persistOutbox([entry({ event_id: 'e1' })]);
    expect(__fs.readFile(OUTBOX_FILE_URI)).toBeDefined();

    persistOutbox([]);

    expect(__fs.readFile(OUTBOX_FILE_URI)).toBeUndefined();
    expect(loadPersistedOutbox()).toEqual([]);
  });
});

describe('loadPersistedOutbox — legacy shapes still in the wild', () => {
  it('no file at all yields an empty queue, e.g. first launch', () => {
    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an empty file yields an empty queue instead of throwing out of JSON.parse', () => {
    __fs.seedFile(OUTBOX_FILE_URI, '');

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('a JSON empty array yields an empty queue', () => {
    seed([]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry missing client_occurred_at is dropped, since a persisted entry must carry the full envelope', () => {
    const partial = { type: 'play', event_id: 'e1' };
    seed([partial]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry carrying an unknown key written by a newer app version loads intact rather than being stripped', () => {
    const fromNewerVersion = { ...entry({ event_id: 'e1' }), future_field: 'v2-only' };
    seed([fromNewerVersion]);

    expect(loadPersistedOutbox()).toEqual([fromNewerVersion]);
  });

  it('a null payload round-trips as null rather than being coerced', () => {
    const withNullPayload = { ...entry({ event_id: 'e1' }), payload: null };
    seed([withNullPayload]);

    expect(loadPersistedOutbox()).toEqual([withNullPayload]);
  });

  it('a missing payload field loads intact, since payload is optional', () => {
    const withoutPayload = {
      type: 'play',
      event_id: 'e1',
      client_occurred_at: '2026-07-31T00:00:00.000Z',
    };
    seed([withoutPayload]);

    expect(loadPersistedOutbox()).toEqual([withoutPayload]);
  });
});

describe('loadPersistedOutbox — adversarial: the on-disk file is a trust boundary', () => {
  it('non-JSON bytes degrade to an empty queue instead of throwing', () => {
    __fs.seedFile(OUTBOX_FILE_URI, 'not json at all {{{');

    expect(() => loadPersistedOutbox()).not.toThrow();
    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('a truncated JSON document degrades to an empty queue', () => {
    __fs.seedFile(OUTBOX_FILE_URI, '[{"event_id":"e1","type":"play"');

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('a bare JSON string document is rejected rather than treated as one entry', () => {
    seed('e1');

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('a bare JSON number document is rejected', () => {
    __fs.seedFile(OUTBOX_FILE_URI, '42');

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an array holding null, numbers, strings and nested arrays filters down to nothing, without throwing', () => {
    seed([null, ARBITRARY_NUMBER, 'a-string', NESTED_ARRAY]);

    expect(() => loadPersistedOutbox()).not.toThrow();
    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('drops only the corrupt elements, keeping every valid entry alongside them', () => {
    const good = entry({ event_id: 'keep-me' });
    const alsoGood = entry({ event_id: 'keep-me-too', type: 'wrong_album' });
    seed([null, good, ARBITRARY_NUMBER, alsoGood, NESTED_ARRAY, 'a-string']);

    expect(loadPersistedOutbox()).toEqual([good, alsoGood]);
  });

  it('an entry with a numeric event_id is filtered out', () => {
    seed([{ ...entry(), event_id: 123 }]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry with an empty-string event_id is rejected, since it cannot be deduped or retried', () => {
    seed([entry({ event_id: '' })]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry whose type is not a known discovery event is dropped rather than replayed to the server', () => {
    seed([
      { type: 'not-a-real-type', event_id: 'e1', client_occurred_at: '2026-07-31T00:00:00.000Z' },
    ]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry with no type field is dropped rather than replayed to the server', () => {
    seed([{ event_id: 'e1', client_occurred_at: '2026-07-31T00:00:00.000Z' }]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry whose client_occurred_at is the wrong type is dropped rather than replayed', () => {
    seed([{ type: 'play', event_id: 'e1', client_occurred_at: 42 }]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry whose owner_user_id is not a string is dropped, so a corrupt owner tag cannot bypass the account check', () => {
    seed([{ type: 'play', event_id: 'e1', client_occurred_at: 'now', owner_user_id: 7 }]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('an entry tagged with its owning user round-trips with the tag intact', () => {
    const owned = entry({ owner_user_id: 'user-a' });
    persistOutbox([owned]);

    expect(loadPersistedOutbox()).toEqual([owned]);
  });

  it('keeps a fully-shaped entry beside one missing its envelope, replaying only the valid one', () => {
    const good = entry({ event_id: 'keep-me', type: 'library_add' });
    seed([{ type: 'play', event_id: 'bad' }, good]);

    expect(loadPersistedOutbox()).toEqual([good]);
  });

  it('two entries with an empty-string event_id are both rejected rather than collapsing into one', () => {
    seed([
      entry({ event_id: '', type: 'library_add' }),
      entry({ event_id: '', type: 'wrong_album' }),
    ]);

    expect(loadPersistedOutbox()).toEqual([]);
  });

  it('a __proto__ key on an entry loads as a plain own property, without polluting Object.prototype', () => {
    __fs.seedFile(
      OUTBOX_FILE_URI,
      '[{"event_id":"e1","type":"play","client_occurred_at":"2026-07-31T00:00:00.000Z","__proto__":{"polluted":true}}]',
    );

    const result = loadPersistedOutbox();

    expect(Reflect.get(Object.prototype, 'polluted')).toBeUndefined();
    expect(result).toHaveLength(1);
    expect(result[0]?.event_id).toBe('e1');
  });
});

describe('loadPersistedOutbox — every early-return arm and filter conjunct as a row', () => {
  const validEntry = entry({ event_id: 'e1' });
  const withoutEventId = { type: 'play', client_occurred_at: '2026-07-31T00:00:00.000Z' };
  const withoutType = { event_id: 'e1', client_occurred_at: '2026-07-31T00:00:00.000Z' };
  const unknownType = {
    type: 'archived',
    event_id: 'e1',
    client_occurred_at: '2026-07-31T00:00:00.000Z',
  };
  const withoutOccurredAt = { type: 'play', event_id: 'e1' };

  it.each<[string, string | undefined, OutboxEntry[]]>([
    ['arm 1 — no file at all', undefined, []],
    ['arm 2 — valid JSON that is not an array', JSON.stringify({ foo: 'bar' }), []],
    ['arm 3 — invalid JSON, caught by the try/catch', '{not valid', []],
    ['arm 4 — a valid array of one valid entry', JSON.stringify([validEntry]), [validEntry]],
    ['conjunct 1 — a non-object element (a string)', JSON.stringify(['not-an-object']), []],
    ['conjunct 2 — a null element', JSON.stringify([null]), []],
    ['conjunct 3 — an element whose event_id is absent', JSON.stringify([withoutEventId]), []],
    ['conjunct 4 — an element whose type is absent', JSON.stringify([withoutType]), []],
    ['conjunct 5 — an element whose type is unknown', JSON.stringify([unknownType]), []],
    [
      'conjunct 6 — an element whose client_occurred_at is absent',
      JSON.stringify([withoutOccurredAt]),
      [],
    ],
  ])('%s', (_label, seeded, expected) => {
    if (seeded !== undefined) __fs.seedFile(OUTBOX_FILE_URI, seeded);

    expect(loadPersistedOutbox()).toEqual(expected);
  });

  it('arm 1 short-circuits before ever touching disk, so a read fault queued for it fires on the following real read instead', () => {
    __fs.failNext('read', new Error('should not fire on the no-op'));

    expect(loadPersistedOutbox()).toEqual([]);
    seed([validEntry]);

    expect(loadPersistedOutbox()).toEqual([]);
  });
});

describe('persistOutbox — every branch as a row', () => {
  it('the empty branch with no existing file is a no-op, not a crash', () => {
    persistOutbox([]);

    expect(__fs.readFile(OUTBOX_FILE_URI)).toBeUndefined();
  });

  it('the non-empty branch overwrites an existing file rather than appending to it', () => {
    persistOutbox([entry({ event_id: 'e1' })]);

    persistOutbox([entry({ event_id: 'e2' })]);

    expect(loadPersistedOutbox()).toEqual([entry({ event_id: 'e2' })]);
  });
});

describe('failure injection — a disk failure degrades to in-memory-only, never throws', () => {
  it('a createDirectory failure makes persistOutbox return normally without writing', () => {
    __fs.failNext('createDirectory', new Error('disk full'));

    expect(() => persistOutbox([entry({ event_id: 'e1' })])).not.toThrow();
    expect(__fs.readFile(OUTBOX_FILE_URI)).toBeUndefined();
  });

  it('a createDirectory failure makes loadPersistedOutbox return an empty queue instead of throwing', () => {
    __fs.failNext('createDirectory', new Error('disk full'));

    let result: OutboxEntry[] = [];
    expect(() => {
      result = loadPersistedOutbox();
    }).not.toThrow();
    expect(result).toEqual([]);
  });

  it('a write failure leaves the prior on-disk queue untouched and does not throw', () => {
    persistOutbox([entry({ event_id: 'e1' })]);
    __fs.failNext('write', new Error('disk full'));

    expect(() =>
      persistOutbox([entry({ event_id: 'e1' }), entry({ event_id: 'e2' })]),
    ).not.toThrow();
    expect(loadPersistedOutbox()).toEqual([entry({ event_id: 'e1' })]);
  });

  it('a read failure makes loadPersistedOutbox fall back to an empty queue instead of throwing', () => {
    persistOutbox([entry({ event_id: 'e1' })]);
    __fs.failNext('read', new Error('permission denied'));

    let result: OutboxEntry[] = [];
    expect(() => {
      result = loadPersistedOutbox();
    }).not.toThrow();
    expect(result).toEqual([]);
  });

  it('a delete failure leaves the stale file on disk but still returns normally', () => {
    persistOutbox([entry({ event_id: 'e1' })]);
    __fs.failNext('delete', new Error('file is locked'));

    expect(() => persistOutbox([])).not.toThrow();
    expect(__fs.readFile(OUTBOX_FILE_URI)).toBeDefined();
  });

  it('a write failure is logged with context rather than swallowed into a bare catch', () => {
    const warn = recordLogs();
    __fs.failNext('write', new Error('disk full'));

    persistOutbox([entry({ event_id: 'e1' })]);

    expect(warn.warnings).toContainEqual([
      '[telemetry] failed to persist outbox (1 entries) to critical-outbox.json; keeping in-memory only',
      expect.objectContaining({ message: 'disk full' }),
    ]);
  });
});

describe('idempotence — applying the same write or read twice yields the same result', () => {
  it('persisting the same queue twice leaves the same content on disk as persisting it once', () => {
    const entries = [entry({ event_id: 'e1' }), entry({ event_id: 'e2' })];

    persistOutbox(entries);
    const afterFirst = __fs.readFile(OUTBOX_FILE_URI);
    persistOutbox(entries);
    const afterSecond = __fs.readFile(OUTBOX_FILE_URI);

    expect(afterSecond).toBe(afterFirst);
    expect(loadPersistedOutbox()).toEqual(entries);
  });

  it('loading an unchanged file twice returns equal results both times', () => {
    persistOutbox([entry({ event_id: 'e1' })]);

    const first = loadPersistedOutbox();
    const second = loadPersistedOutbox();

    expect(second).toEqual(first);
  });

  it('persisting an empty queue when no file exists yet is a no-op, not an error', () => {
    expect(() => persistOutbox([])).not.toThrow();

    expect(__fs.readFile(OUTBOX_FILE_URI)).toBeUndefined();
  });
});

describe('an injected FileStore scopes the persisted outbox to it', () => {
  const MEMORY_OUTBOX_URI = 'memory://document/telemetry/critical-outbox.json';
  let store: MemoryFileStore;

  beforeEach(() => {
    store = createMemoryFileStore();
    useFileStore(store);
  });

  it('persists to and loads from the injected store, leaving the device mock untouched', () => {
    const entries = [entry({ event_id: 'e1' })];

    persistOutbox(entries);

    expect(store.files.get(MEMORY_OUTBOX_URI)).toBe(JSON.stringify({ schemaVersion: 1, entries }));
    expect(__fs.allFiles()).toEqual({});
    expect(loadPersistedOutbox()).toEqual(entries);

    persistOutbox([]);
    expect(store.files.has(MEMORY_OUTBOX_URI)).toBe(false);
  });

  it('a file seeded only in the device mock is invisible to a module bound to the injected store', () => {
    seed([entry({ event_id: 'device-only' })]);

    expect(loadPersistedOutbox()).toEqual([]);
  });
});

describe('durability', () => {
  const OUTBOX_URI = 'memory://document/telemetry/critical-outbox.json';
  const TEMP_URI = `${OUTBOX_URI}.tmp`;

  function entry(eventId: string): OutboxEntry {
    return {
      type: 'library_add',
      event_id: eventId,
      client_occurred_at: '2026-09-15T00:00:00.000Z',
    };
  }

  let store: MemoryFileStore;
  let warn: RecordedLogs;

  beforeEach(() => {
    store = createMemoryFileStore();
    useFileStore(store);
    warn = recordLogs();
  });

  function warnings(): string[] {
    return warn.warnings.map((call) => String(call[0]));
  }

  describe('a corrupt or unreadable outbox is reported, not silently emptied', () => {
    it('a truncated outbox logs a warning naming the file and the parse error, without its contents', () => {
      store.files.set(OUTBOX_URI, '{"schemaVersion":1,"entries":[{"event_id":"secret-event","payl');

      expect(loadPersistedOutbox()).toEqual([]);

      expect(warnings()).toEqual([
        '[telemetry] critical-outbox.json is corrupt (SyntaxError); treating it as empty',
      ]);
      expect(warnings().join()).not.toContain('secret-event');
    });

    it('an outbox that cannot be read logs a warning naming the file and the error', () => {
      store.openDirectory = (): StoredDirectory => {
        throw new Error('EIO');
      };

      expect(loadPersistedOutbox()).toEqual([]);

      expect(warnings()).toEqual([
        '[telemetry] could not read critical-outbox.json (Error); treating it as empty',
      ]);
    });

    it.each<[string, string]>([
      ['a JSON object with no entries', '{"foo":"bar"}'],
      ['a JSON null', 'null'],
    ])('%s logs a warning rather than passing for an empty queue', (_label, contents) => {
      store.files.set(OUTBOX_URI, contents);

      expect(loadPersistedOutbox()).toEqual([]);

      expect(warnings()).toEqual([
        '[telemetry] critical-outbox.json is not an outbox; treating it as empty',
      ]);
    });

    it('a missing outbox is a legitimate empty queue and logs nothing', () => {
      expect(loadPersistedOutbox()).toEqual([]);
      expect(warn.warnings).toEqual([]);
    });
  });

  describe('the outbox carries a schema version and older versions are migrated', () => {
    it('persistOutbox stamps the current schema version around the entries', () => {
      persistOutbox([entry('e1')]);

      expect(JSON.parse(store.files.get(OUTBOX_URI)!)).toEqual({
        schemaVersion: OUTBOX_SCHEMA_VERSION,
        entries: [entry('e1')],
      });
    });

    it('an unversioned outbox array from before versioning is migrated with every entry preserved', () => {
      store.files.set(OUTBOX_URI, JSON.stringify([entry('e1'), entry('e2')]));

      expect(loadPersistedOutbox()).toEqual([entry('e1'), entry('e2')]);
      expect(warn.warnings).toEqual([]);
    });

    it('an outbox from a newer build is read best-effort with a warning, not dropped', () => {
      store.files.set(OUTBOX_URI, JSON.stringify({ schemaVersion: 7, entries: [entry('e1')] }));

      expect(loadPersistedOutbox()).toEqual([entry('e1')]);
      expect(warnings()).toEqual([
        '[telemetry] critical-outbox.json has schema version 7, newer than 1; reading what this version understands',
      ]);
    });
  });

  describe('outbox writes go through a temp file and a rename', () => {
    it('persistOutbox leaves only the committed file behind', () => {
      persistOutbox([entry('e1')]);

      expect([...store.files.keys()]).toEqual([OUTBOX_URI]);
    });

    it('a kill mid-write leaves a half-written temp file, and the previous queue still loads', () => {
      persistOutbox([entry('e1'), entry('e2')]);
      store.files.set(TEMP_URI, '{"schemaVersion":1,"entries":[{"event_');

      expect(loadPersistedOutbox()).toEqual([entry('e1'), entry('e2')]);
      expect(warn.warnings).toEqual([]);
    });

    it('a kill between removing the old outbox and the rename still loads the completed write', () => {
      store.files.set(TEMP_URI, JSON.stringify({ schemaVersion: 1, entries: [entry('e3')] }));

      expect(loadPersistedOutbox()).toEqual([entry('e3')]);
    });

    it('draining the queue removes a leftover temp file too, so it cannot resurrect sent events', () => {
      persistOutbox([entry('e1')]);
      store.files.set(TEMP_URI, JSON.stringify({ schemaVersion: 1, entries: [entry('e1')] }));

      persistOutbox([]);

      expect(store.files.size).toBe(0);
      expect(loadPersistedOutbox()).toEqual([]);
    });
  });
});

describe('loadPersistedOutbox — the user_action and failure_shown types (#2860)', () => {
  it('replays a queued user_action and failure_shown after a restart instead of dropping them', () => {
    const entries = [
      operationalEntry('ua-1', 'user_action', {
        action: 'library.retry',
        outcome: 'failed',
        status: 500,
      }),
      operationalEntry('fs-1', 'failure_shown', {
        surface: 'alert.delete_track',
        message: 'could not delete',
      }),
    ];

    persistOutbox(entries);

    expect(loadPersistedOutbox()).toEqual(entries);
  });

  it('drops near-miss spellings of the new types rather than replaying them to the server', () => {
    seed(
      [
        'User_Action',
        'user-action',
        'userAction',
        'user_action ',
        'failure_show',
        'failure_shown_',
      ].map((type, i) => ({
        type,
        event_id: `e${i}`,
        client_occurred_at: '2026-07-31T00:00:00.000Z',
      })),
    );

    expect(loadPersistedOutbox()).toEqual([]);
  });
});
