const BYTES_PER_KB = 1024;
const MAX_CACHE_MB = 200;
const BYTES_PER_MB = BYTES_PER_KB * BYTES_PER_KB;

const MAX_CACHE_BYTES = MAX_CACHE_MB * BYTES_PER_MB;
const QUOTA_SHARE = 0.1;

export interface CacheEntry {
  readonly trackId: string;
  readonly bytes: number;
  readonly usedAt: number;
}

export interface Admission {
  readonly admit: boolean;
  readonly evict: readonly string[];
}

export function capFor(quotaBytes: number | null): number {
  if (quotaBytes === null || !Number.isFinite(quotaBytes) || quotaBytes <= 0)
    return MAX_CACHE_BYTES;
  return Math.min(MAX_CACHE_BYTES, Math.floor(quotaBytes * QUOTA_SHARE));
}

function totalBytes(entries: readonly CacheEntry[]): number {
  return entries.reduce((sum, entry) => sum + entry.bytes, 0);
}

export function admission(
  entries: readonly CacheEntry[],
  incoming: CacheEntry,
  cap: number,
): Admission {
  if (incoming.bytes > cap) return { admit: false, evict: [] };
  const others = entries.filter((entry) => entry.trackId !== incoming.trackId);
  const oldestFirst = [...others].sort((a, b) => a.usedAt - b.usedAt);
  const evict: string[] = [];
  let held = totalBytes(others);
  for (const entry of oldestFirst) {
    if (held + incoming.bytes <= cap) break;
    evict.push(entry.trackId);
    held -= entry.bytes;
  }
  return { admit: true, evict };
}

export function touched(
  entries: readonly CacheEntry[],
  trackId: string,
  usedAt: number,
): CacheEntry[] {
  return entries.map((entry) => (entry.trackId === trackId ? { ...entry, usedAt } : entry));
}

export function withEntry(entries: readonly CacheEntry[], incoming: CacheEntry): CacheEntry[] {
  return [...entries.filter((entry) => entry.trackId !== incoming.trackId), incoming];
}

export function withoutEntries(
  entries: readonly CacheEntry[],
  trackIds: readonly string[],
): CacheEntry[] {
  return entries.filter((entry) => !trackIds.includes(entry.trackId));
}
