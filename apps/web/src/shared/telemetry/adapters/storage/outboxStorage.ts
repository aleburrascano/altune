import type { PrefsStorage } from '@shared/devicePrefs';
import type {
  ClientEventType,
  EventPayload,
  PayloadValue,
  Row,
  Scalar,
} from '@shared/telemetry/core/events';
import { EVENT_TYPES } from '@shared/telemetry/core/events';
import type { OutboxEntry } from '@shared/telemetry/core/outbox';
import type { OutboxStore, TelemetryLog } from '@shared/telemetry/ports/telemetry';

const STORAGE_KEY = 'altune-telemetry-outbox';
const SCHEMA_VERSION = 1;
const NOTHING_STORED = '';

function isRecord(value: unknown): value is Readonly<Record<string, unknown>> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isScalar(value: unknown): value is Scalar {
  if (value === null || typeof value === 'string' || typeof value === 'boolean') return true;
  return typeof value === 'number' && Number.isFinite(value);
}

function isRow(value: unknown): value is Row {
  return isRecord(value) && Object.values(value).every(isScalar);
}

function isPayloadValue(value: unknown): value is PayloadValue {
  if (isScalar(value) || isRow(value)) return true;
  return Array.isArray(value) && (value.every(isScalar) || value.every(isRow));
}

function payloadOf(value: Readonly<Record<string, unknown>>): EventPayload | undefined {
  const payload: Record<string, PayloadValue> = {};
  for (const [key, inner] of Object.entries(value)) {
    if (!isPayloadValue(inner)) return undefined;
    payload[key] = inner;
  }
  return payload;
}

function typeOf(value: unknown): ClientEventType | undefined {
  return EVENT_TYPES.find((type) => type === value);
}

function textOrUndefined(value: unknown): string | undefined {
  return typeof value === 'string' ? value : undefined;
}

function entryOf(value: unknown): OutboxEntry | undefined {
  if (!isRecord(value) || !isRecord(value.event)) return undefined;
  const { event, owner, open } = value;
  const type = typeOf(event.type);
  const id = event.event_id;
  const at = event.client_occurred_at;
  if (type === undefined || typeof id !== 'string' || id === '' || typeof at !== 'string') {
    return undefined;
  }
  if (owner !== null && typeof owner !== 'string') return undefined;
  if (open !== undefined && typeof open !== 'boolean') return undefined;
  const body = event.payload;
  const payload = isRecord(body) ? payloadOf(body) : undefined;
  if (body !== undefined && payload === undefined) return undefined;
  const searchId = textOrUndefined(event.search_id);
  const correlationId = textOrUndefined(event.correlation_id);
  return {
    owner,
    open: open === true,
    event: {
      type,
      event_id: id,
      client_occurred_at: at,
      ...(searchId === undefined ? undefined : { search_id: searchId }),
      ...(correlationId === undefined ? undefined : { correlation_id: correlationId }),
      ...(payload === undefined ? undefined : { payload }),
    },
  };
}

function rowsOf(text: string): readonly unknown[] {
  const parsed: unknown = JSON.parse(text);
  const rows = isRecord(parsed) ? parsed.entries : undefined;
  if (!Array.isArray(rows)) throw new Error('the stored outbox has no entries list');
  return rows;
}

export function createOutboxStorage(storage: PrefsStorage, log: TelemetryLog): OutboxStore {
  function load(): OutboxEntry[] {
    const text = storage.read(STORAGE_KEY);
    if (text === null || text === NOTHING_STORED) return [];
    try {
      const rows = rowsOf(text);
      const kept = rows.map(entryOf).filter((entry) => entry !== undefined);
      if (kept.length !== rows.length) {
        log.warn(`[telemetry] dropped ${rows.length - kept.length} unreadable stored events`);
      }
      return kept;
    } catch (error) {
      log.warn('[telemetry] the stored outbox could not be read; starting empty', error);
      return [];
    }
  }

  function save(entries: readonly OutboxEntry[]): void {
    if (entries.length === 0) storage.write(STORAGE_KEY, NOTHING_STORED);
    else storage.write(STORAGE_KEY, JSON.stringify({ schemaVersion: SCHEMA_VERSION, entries }));
  }

  return { load, save };
}
