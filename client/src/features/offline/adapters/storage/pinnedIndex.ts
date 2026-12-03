import {
  defaultFileStore,
  readVersionedEntries,
  writeDocumentAtomically,
  type SchemaSpec,
  createFileStoreSlot,
  type FileStore,
  type StoredDirectory,
  type StoredFile,
} from '@shared/files';
import { warn } from '@shared/log';
import { isRecord } from '@shared/apiClient';
import { userIdOrNull, type UserId } from '@shared/catalog';
import { narrowIndex, type PinnedEntry } from '@features/offline/core/pinnedEntry';

const INDEX_DIR = 'offline';
const INDEX_FILE = 'pinned.json';
const OWNER_FILE = 'pinned-owner';
const INDEX_SCHEMA_VERSION = 1;
const INDEX_WRITE_DELAY_MS = 2_000;

const INDEX_SCHEMA: SchemaSpec = {
  current: INDEX_SCHEMA_VERSION,
  migrations: [(bareMap) => ({ schemaVersion: 1, entries: bareMap })],
};

export function createPinnedIndex() {
  const fileStore = createFileStoreSlot(defaultFileStore);
  let pendingEntries: Record<string, PinnedEntry> | null = null;
  let pendingTimer: ReturnType<typeof setTimeout> | null = null;

  function setPinnedIndexFileStore(store?: FileStore): void {
    fileStore.set(store);
  }

  function offlineDir(): StoredDirectory {
    return fileStore.ensureDir(INDEX_DIR);
  }

  function offlineFile(name: string): StoredFile {
    return offlineDir().openFile(name);
  }

  function loadIndex(): Record<string, PinnedEntry> {
    const read = readVersionedEntries('[offline]', INDEX_FILE, offlineDir, INDEX_SCHEMA);
    if (read.status !== 'read') return {};
    if (!isRecord(read.entries)) {
      warn(`[offline] ${INDEX_FILE} is not a pinned index; treating it as empty`);
      return {};
    }
    const { entries, dropped } = narrowIndex(read.entries);
    if (dropped > 0) warn(`[offline] dropped ${dropped} malformed pinned entries at load`);
    return entries;
  }

  function cancelPendingSave(): void {
    if (pendingTimer !== null) clearTimeout(pendingTimer);
    pendingTimer = null;
    pendingEntries = null;
  }

  function scheduleSaveIndex(entries: Record<string, PinnedEntry>): void {
    pendingEntries = entries;
    pendingTimer ??= setTimeout(flushIndex, INDEX_WRITE_DELAY_MS);
  }

  function flushIndex(): void {
    if (pendingEntries !== null) saveIndex(pendingEntries);
  }

  function saveIndex(entries: Record<string, PinnedEntry>): void {
    cancelPendingSave();
    try {
      const document = { schemaVersion: INDEX_SCHEMA_VERSION, entries };
      writeDocumentAtomically(offlineDir(), INDEX_FILE, JSON.stringify(document));
    } catch (error) {
      warn('[offline] failed to persist pinned index; keeping in-memory only', {
        file: INDEX_FILE,
        entryCount: Object.keys(entries).length,
        error,
      });
    }
  }

  function readOwner(): UserId | null {
    try {
      const file = offlineFile(OWNER_FILE);
      return file.exists ? userIdOrNull(file.textSync()) : null;
    } catch (error) {
      warn('[offline] could not read the pinned owner', error);
      return null;
    }
  }

  function writeOwner(userId: UserId): void {
    try {
      offlineFile(OWNER_FILE).write(userId);
    } catch (error) {
      warn('[offline] failed to persist pinned owner; downloads will be cleared next launch', {
        file: OWNER_FILE,
        userId,
        error,
      });
    }
  }

  return {
    setPinnedIndexFileStore,
    loadIndex,
    scheduleSaveIndex,
    flushIndex,
    saveIndex,
    readOwner,
    writeOwner,
  };
}

export type PinnedIndex = ReturnType<typeof createPinnedIndex>;
