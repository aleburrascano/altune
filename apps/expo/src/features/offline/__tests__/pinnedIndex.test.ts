import {
  downloadingEntry,
  failedEntry,
  queuedEntry,
  readyEntry,
  type PinnedEntry,
} from '@features/offline/core/pinned/entry';
import { createPinnedIndex } from '@features/offline/adapters/storage/pinnedIndex';
import { deviceFileStore, type StoredDirectory } from '@shared/files';
import {
  createMemoryFileStore,
  type MemoryFileStore,
} from '@testing/fakes/files/inMemoryFileStore';
import { asTrackId, asUserId, type TrackId } from '@shared/catalog';
import { expectType, type IsExactlyAssignable, type Not } from '@testing/typeAssertions';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';

const { loadIndex, saveIndex, setPinnedIndexFileStore, readOwner, writeOwner } =
  createPinnedIndex(deviceFileStore);

const TOO_LONG_ID_LENGTH = 129;
const OWNER_URI = 'memory://document/offline/pinned-owner';

const INDEX_SCHEMA_VERSION = 1;

const INDEX_URI = 'memory://document/offline/pinned.json';
const TEMP_URI = `${INDEX_URI}.tmp`;

const t1: PinnedEntry = { trackId: asTrackId('t1'), status: 'ready', uri: 'file:///audio/t1.mp3' };
const t2: PinnedEntry = { trackId: asTrackId('t2'), status: 'queued' };

let store: MemoryFileStore;
let logged: RecordedLogs;

beforeEach(() => {
  store = createMemoryFileStore();
  setPinnedIndexFileStore(store);
  logged = recordLogs();
});

afterEach(() => {
  setPinnedIndexFileStore();
});

function warnings(): string[] {
  return logged.warnings.map((call) => String(call[0]));
}

describe('a corrupt or unreadable index is reported, not silently emptied', () => {
  it('a truncated pinned.json logs a warning naming the file and the parse error, without its contents', () => {
    store.files.set(
      INDEX_URI,
      '{"schemaVersion":1,"entries":{"secret-track":{"trackId":"secret-track","sta',
    );

    expect(loadIndex()).toEqual({});

    expect(warnings()).toEqual([
      '[offline] pinned.json is corrupt (SyntaxError); treating it as empty',
    ]);
    expect(warnings().join()).not.toContain('secret-track');
  });

  it('an index that cannot be read logs a warning naming the file and the error', () => {
    store.files.set(INDEX_URI, JSON.stringify({ schemaVersion: 1, entries: { t1 } }));
    store.openDirectory = (): StoredDirectory => {
      throw new Error('EIO');
    };

    expect(loadIndex()).toEqual({});

    expect(warnings()).toEqual([
      '[offline] could not read pinned.json (Error); treating it as empty',
    ]);
  });

  it('valid JSON that is not an index logs a warning rather than passing for an empty library', () => {
    store.files.set(INDEX_URI, '[1,2,3]');

    expect(loadIndex()).toEqual({});

    expect(warnings()).toEqual([
      '[offline] pinned.json is not a pinned index; treating it as empty',
    ]);
  });

  it('a missing index is a legitimate empty library and logs nothing', () => {
    expect(loadIndex()).toEqual({});
    expect(logged.warnings).toEqual([]);
  });
});

describe('the index carries a schema version and older versions are migrated', () => {
  it('saveIndex stamps the current schema version around the entries', () => {
    saveIndex({ t1 });

    expect(JSON.parse(store.files.get(INDEX_URI)!)).toEqual({
      schemaVersion: INDEX_SCHEMA_VERSION,
      entries: { t1 },
    });
  });

  it('an unversioned index from before versioning is migrated with every entry preserved', () => {
    store.files.set(INDEX_URI, JSON.stringify({ t1, t2 }));

    expect(loadIndex()).toEqual({ t1, t2 });
    expect(logged.warnings).toEqual([]);
  });

  it('an index from a newer build is read best-effort with a warning, not dropped', () => {
    store.files.set(INDEX_URI, JSON.stringify({ schemaVersion: 99, entries: { t1 }, added: true }));

    expect(loadIndex()).toEqual({ t1 });
    expect(warnings()).toEqual([
      '[offline] pinned.json has schema version 99, newer than 1; reading what this version understands',
    ]);
  });
});

describe('an index written before tracks carried an identity_key', () => {
  it('loads every entry, because a pinned entry holds no track metadata to re-decode', () => {
    store.files.set(
      INDEX_URI,
      '{"schemaVersion":1,"entries":{"t1":{"trackId":"t1","status":"ready","uri":"file:///audio/t1.mp3"},"t2":{"trackId":"t2","status":"queued"}}}',
    );

    expect(loadIndex()).toEqual({ t1, t2 });
    expect(warnings()).toEqual([]);
  });
});

describe('index writes go through a temp file and a rename', () => {
  it('saveIndex leaves only the committed file behind', () => {
    saveIndex({ t1 });

    expect([...store.files.keys()]).toEqual([INDEX_URI]);
  });

  it('a kill mid-write leaves a half-written temp file, and the previous index still loads', () => {
    saveIndex({ t1, t2 });
    store.files.set(TEMP_URI, '{"schemaVersion":1,"entries":{"t1":');

    expect(loadIndex()).toEqual({ t1, t2 });
    expect(logged.warnings).toEqual([]);
  });

  it('a write whose rename fails keeps the previous index on disk', () => {
    saveIndex({ t1, t2 });
    const openDirectory = store.openDirectory;
    store.openDirectory = (name) => {
      const dir = openDirectory(name);
      return {
        ...dir,
        exists: dir.exists,
        openFile: (fileName) => ({
          ...dir.openFile(fileName),
          moveTo: () => {
            throw new Error('killed');
          },
        }),
      };
    };

    saveIndex({});
    store.openDirectory = openDirectory;

    expect(loadIndex()).toEqual({ t1, t2 });
  });

  it('a kill between removing the old index and the rename still loads the completed write', () => {
    store.files.set(TEMP_URI, JSON.stringify({ schemaVersion: 1, entries: { t2 } }));

    expect(loadIndex()).toEqual({ t2 });
  });
});

const TRACK_ID = asTrackId('t1');
const AUDIO_URI = 'file:///document/offline-audio/t1.mp3';

describe('a pinned entry carries only the fields its status has', () => {
  it('refuses a ready entry with no uri, and a track with no file that carries one', () => {
    expectType<Not<IsExactlyAssignable<{ trackId: TrackId; status: 'ready' }, PinnedEntry>>>();
    expectType<
      Not<IsExactlyAssignable<{ trackId: TrackId; status: 'queued'; uri: string }, PinnedEntry>>
    >();
    expectType<
      Not<IsExactlyAssignable<{ trackId: TrackId; status: 'failed'; uri: string }, PinnedEntry>>
    >();
  });

  it('records a downloaded version only when the download reported one', () => {
    expect(readyEntry(TRACK_ID, AUDIO_URI)).toStrictEqual({
      trackId: TRACK_ID,
      status: 'ready',
      uri: AUDIO_URI,
    });
    expect(readyEntry(TRACK_ID, AUDIO_URI, 'v3')).toStrictEqual({
      trackId: TRACK_ID,
      status: 'ready',
      uri: AUDIO_URI,
      version: 'v3',
    });
  });

  it('builds a queued, downloading or failed entry from its track id alone', () => {
    expect(queuedEntry(TRACK_ID)).toStrictEqual({ trackId: TRACK_ID, status: 'queued' });
    expect(downloadingEntry(TRACK_ID)).toStrictEqual({ trackId: TRACK_ID, status: 'downloading' });
    expect(failedEntry(TRACK_ID)).toStrictEqual({ trackId: TRACK_ID, status: 'failed' });
  });
});

describe('the pinned owner', () => {
  it('reads back the user id that was written', () => {
    writeOwner(asUserId('user-1'));

    expect(readOwner()).toBe('user-1');
  });

  it('reads nothing when no owner was written', () => {
    expect(readOwner()).toBeNull();
  });

  it.each(['', 'a/b', '../x', 'x'.repeat(TOO_LONG_ID_LENGTH)])(
    'reads nothing from an owner file holding %p, so the downloads are cleared',
    (garbage) => {
      store.files.set(OWNER_URI, garbage);

      expect(readOwner()).toBeNull();
    },
  );
});
