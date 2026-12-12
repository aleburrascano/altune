import { isRecord } from '@shared/apiClient';
import {
  createFileStoreSlot,
  deleteDocument,
  readVersionedEntries,
  writeDocumentAtomically,
  type FileStore,
  type SchemaSpec,
  type StoredDirectory,
} from '@shared/files';
import { currentEventType, type ClientEventType } from '@shared/telemetry/core/operationalEvent';
import type { OutboxEntry } from '@shared/telemetry/core/outboxEntries';
import type { OutboxStore, TelemetryLog } from '@shared/telemetry/ports/telemetry';

const OUTBOX_DIR = 'telemetry';
const OUTBOX_FILE = 'critical-outbox.json';

const CLIENT_EVENT_TYPES: Record<ClientEventType, true> = {
  results_shown: true,
  result_clicked: true,
  play: true,
  skip: true,
  completed: true,
  library_add: true,
  wrong_album: true,
  search_failed: true,
  search_degraded: true,
  playback_health: true,
  search_detail_health: true,
  download_ui: true,
  client_error: true,
  user_action: true,
  failure_shown: true,
  sse_reconnect: true,
  outbox_flush_failed: true,
  download_failed: true,
  screen_view: true,
  play_start: true,
  action_performed: true,
};

function isClientEventType(value: unknown): value is ClientEventType {
  return typeof value === 'string' && Object.hasOwn(CLIENT_EVENT_TYPES, value);
}

function isPersistedEntry(e: unknown): e is OutboxEntry {
  if (!isRecord(e)) return false;
  const record = e;
  if (!isClientEventType(record['type'])) return false;
  if (typeof record['event_id'] !== 'string' || record['event_id'].length === 0) return false;
  if (record['owner_user_id'] !== undefined && typeof record['owner_user_id'] !== 'string') {
    return false;
  }
  return typeof record['client_occurred_at'] === 'string';
}

function withCurrentType(entry: unknown): unknown {
  if (!isRecord(entry)) return entry;
  const type = currentEventType(entry['type']);
  return type === entry['type'] ? entry : { ...entry, type };
}

const OUTBOX_SCHEMA_VERSION = 1;

const OUTBOX_SCHEMA: SchemaSpec = {
  current: OUTBOX_SCHEMA_VERSION,
  migrations: [(bareArray) => ({ schemaVersion: 1, entries: bareArray })],
};

function parsePersistedEntries(entries: readonly unknown[], log: TelemetryLog): OutboxEntry[] {
  const kept: OutboxEntry[] = [];
  for (const raw of entries) {
    const entry = withCurrentType(raw);
    if (isPersistedEntry(entry)) kept.push(entry);
  }
  const dropped = entries.length - kept.length;
  if (dropped > 0) log.warn(`[telemetry] dropped ${dropped} malformed outbox entries at load`);
  return kept;
}

export function createOutboxStore(files: FileStore, log: TelemetryLog): OutboxStore {
  const slot = createFileStoreSlot(files);
  function outboxDir(): StoredDirectory {
    return slot.ensureDir(OUTBOX_DIR);
  }

  function load(): OutboxEntry[] {
    const read = readVersionedEntries('[telemetry]', OUTBOX_FILE, outboxDir, OUTBOX_SCHEMA);
    if (read.status !== 'read') return [];
    if (!Array.isArray(read.entries)) {
      log.warn(`[telemetry] ${OUTBOX_FILE} is not an outbox; treating it as empty`);
      return [];
    }
    return parsePersistedEntries(read.entries, log);
  }

  function save(entries: readonly OutboxEntry[]): void {
    try {
      const dir = outboxDir();
      if (entries.length === 0) {
        deleteDocument(dir, OUTBOX_FILE);
        return;
      }
      const document = { schemaVersion: OUTBOX_SCHEMA_VERSION, entries };
      writeDocumentAtomically(dir, OUTBOX_FILE, JSON.stringify(document));
    } catch (error) {
      log.warn(
        `[telemetry] failed to persist outbox (${entries.length} entries) to ${OUTBOX_FILE}; keeping in-memory only`,
        error,
      );
    }
  }

  return { load, save };
}
