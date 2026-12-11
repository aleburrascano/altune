import type { ClientEventType, WireEvent } from '@shared/telemetry/core/events';

export const MAX_ENTRIES = 1_000;
export const MAX_DIAGNOSTIC_ENTRIES = 100;
export const BATCH_SIZE = 5;
export const FLUSH_DELAY_MS = 10_000;
export const SAVE_DELAY_MS = 1_000;

export interface OutboxEntry {
  readonly event: WireEvent;
  readonly owner: string | null;
  readonly open: boolean;
}

const DIAGNOSTIC_TYPES: ReadonlySet<ClientEventType> = new Set<ClientEventType>([
  'download_ui',
  'client_error',
]);

function idOf(entry: OutboxEntry): string {
  return entry.event.event_id;
}

function isDiagnostic(entry: OutboxEntry): boolean {
  return DIAGNOSTIC_TYPES.has(entry.event.type);
}

function newest(entries: readonly OutboxEntry[], max: number): readonly OutboxEntry[] {
  return entries.length <= max ? entries : entries.slice(entries.length - max);
}

export function capOutbox(
  entries: readonly OutboxEntry[],
  max: number,
  maxDiagnostic: number,
): OutboxEntry[] {
  const labels = newest(
    entries.filter((entry) => !isDiagnostic(entry)),
    max,
  );
  const room = Math.max(0, Math.min(maxDiagnostic, max - labels.length));
  const diagnostics = newest(entries.filter(isDiagnostic), room);
  const kept = new Set([...labels, ...diagnostics].map(idOf));
  return entries.filter((entry) => kept.has(idOf(entry)));
}

export function dedupeById(entries: readonly OutboxEntry[]): OutboxEntry[] {
  const byId = new Map<string, OutboxEntry>();
  for (const entry of entries) byId.set(idOf(entry), entry);
  return [...byId.values()];
}

export function nextBatch(
  queue: readonly OutboxEntry[],
  attempted: ReadonlySet<string>,
  size: number,
): OutboxEntry[] {
  return queue.filter((entry) => !attempted.has(idOf(entry))).slice(0, size);
}

export function isOwnedBy(entry: OutboxEntry, owner: string | null): boolean {
  return entry.open || entry.owner === owner;
}

export function keepForOwner(entries: readonly OutboxEntry[], owner: string | null): OutboxEntry[] {
  return owner === null ? [...entries] : entries.filter((entry) => isOwnedBy(entry, owner));
}

export function keepOpen(entries: readonly OutboxEntry[]): OutboxEntry[] {
  return entries.filter((entry) => entry.open);
}
