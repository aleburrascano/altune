import { fieldsOf, listOf, numberOf, textOf } from '@shared/apiClient';
import type { ApiFetch } from '@shared/apiClient';
import { warn } from '@shared/log';
import {
  admission,
  capFor,
  touched,
  withEntry,
  withoutEntries,
} from '@features/playback/core/audioCache';
import type { CacheEntry } from '@features/playback/core/audioCache';
import type { AudioStore } from '@features/playback/ports/playbackPorts';

const AUDIO_CACHE_NAME = 'altune-audio-v1';

const KEY_ORIGIN = 'https://altune-audio.invalid';
const INDEX_KEY = `${KEY_ORIGIN}/index`;
const AUDIO_TYPE_PREFIX = 'audio/';
const QUOTA_EXCEEDED = 'QuotaExceededError';
const EVICT_SHARE_DIVISOR = 2;

export interface AudioCacheBucket {
  match(key: string): Promise<Response | undefined>;
  put(key: string, response: Response): Promise<void>;
  delete(key: string): Promise<boolean>;
}

export interface AudioCacheStorage {
  open(name: string): Promise<AudioCacheBucket>;
  delete(name: string): Promise<boolean>;
}

export interface ObjectUrls {
  create(blob: Blob): string;
  revoke(url: string): void;
}

export interface AudioStoreDeps {
  readonly storage: AudioCacheStorage | null;
  readonly streamUrl: (trackId: string) => string;
  readonly fetchAudio: ApiFetch;
  readonly objectUrls: ObjectUrls;
  readonly quotaBytes: () => Promise<number | null>;
  readonly now: () => number;
}

interface Opened {
  readonly bucket: AudioCacheBucket;
  readonly cap: number;
}

function keyFor(trackId: string): string {
  return `${KEY_ORIGIN}/track/${encodeURIComponent(trackId)}`;
}

function entryOf(value: unknown, at: string): CacheEntry {
  const fields = fieldsOf(value, at);
  return {
    trackId: textOf(fields['trackId'], `${at}.trackId`),
    bytes: numberOf(fields['bytes'], `${at}.bytes`),
    usedAt: numberOf(fields['usedAt'], `${at}.usedAt`),
  };
}

function responseOf(blob: Blob): Response {
  return new Response(blob, { headers: { 'Content-Type': blob.type } });
}

function isQuotaError(error: unknown): boolean {
  return (
    typeof error === 'object' && error !== null && 'name' in error && error.name === QUOTA_EXCEEDED
  );
}

export function createAudioStore(deps: AudioStoreDeps): AudioStore {
  let entries: readonly CacheEntry[] = [];
  let opening: Promise<Opened | null> | null = null;
  let writes: Promise<void> = Promise.resolve();
  let generation = 0;

  async function loadIndex(storage: AudioCacheStorage, bucket: AudioCacheBucket): Promise<void> {
    const owned = generation;
    const stored = await bucket.match(INDEX_KEY);
    if (stored === undefined) return;
    try {
      const parsed: unknown = await stored.json();
      const loaded = listOf(parsed, 'audio cache index', entryOf);
      if (owned === generation) entries = loaded;
    } catch (error) {
      warn('[playback] the local audio cache index is unreadable; starting it again', error);
      entries = [];
      await storage.delete(AUDIO_CACHE_NAME);
    }
  }

  async function openBucket(): Promise<Opened | null> {
    const { storage } = deps;
    if (storage === null) return null;
    try {
      const bucket = await storage.open(AUDIO_CACHE_NAME);
      await loadIndex(storage, bucket);
      return { bucket, cap: capFor(await deps.quotaBytes()) };
    } catch (error) {
      warn('[playback] the local audio cache could not be opened', error);
      return null;
    }
  }

  function opened(): Promise<Opened | null> {
    opening ??= openBucket();
    return opening;
  }

  function persist(bucket: AudioCacheBucket): void {
    const snapshot = JSON.stringify(entries);
    writes = writes
      .then(() => bucket.put(INDEX_KEY, new Response(snapshot)))
      .catch((error: unknown) => {
        warn('[playback] could not save the local audio cache index', error);
      });
  }

  async function dropTracks(bucket: AudioCacheBucket, trackIds: readonly string[]): Promise<void> {
    entries = withoutEntries(entries, trackIds);
    await Promise.all(trackIds.map((trackId) => bucket.delete(keyFor(trackId))));
  }

  async function putWithRoom(bucket: AudioCacheBucket, trackId: string, blob: Blob): Promise<void> {
    try {
      await bucket.put(keyFor(trackId), responseOf(blob));
    } catch (error) {
      if (!isQuotaError(error)) throw error;
      const oldest = [...entries].sort((a, b) => a.usedAt - b.usedAt);
      await dropTracks(
        bucket,
        oldest
          .slice(0, Math.ceil(oldest.length / EVICT_SHARE_DIVISOR))
          .map((entry) => entry.trackId),
      );
      await bucket.put(keyFor(trackId), responseOf(blob));
    }
  }

  async function open(trackId: string): ReturnType<AudioStore['open']> {
    const cache = await opened();
    if (cache === null || !entries.some((entry) => entry.trackId === trackId)) return null;
    const stored = await cache.bucket.match(keyFor(trackId));
    if (stored === undefined) {
      entries = withoutEntries(entries, [trackId]);
      persist(cache.bucket);
      return null;
    }
    const url = deps.objectUrls.create(await stored.blob());
    entries = touched(entries, trackId, deps.now());
    persist(cache.bucket);
    return {
      url,
      release: () => {
        deps.objectUrls.revoke(url);
      },
    };
  }

  async function fill(trackId: string, signal: AbortSignal): Promise<void> {
    const owned = generation;
    const cache = await opened();
    if (cache === null || entries.some((entry) => entry.trackId === trackId)) return;
    const reply = await deps.fetchAudio(deps.streamUrl(trackId), { signal });
    if (!reply.ok) throw new Error(`audio stream answered ${String(reply.status)}`);
    const blob = await reply.blob();
    if (!blob.type.startsWith(AUDIO_TYPE_PREFIX)) throw new Error('audio stream is not audio');
    const incoming: CacheEntry = { trackId, bytes: blob.size, usedAt: deps.now() };
    const plan = admission(entries, incoming, cache.cap);
    if (!plan.admit || signal.aborted || owned !== generation) return;
    await dropTracks(cache.bucket, plan.evict);
    await putWithRoom(cache.bucket, trackId, blob);
    if (owned !== generation) return;
    entries = withEntry(entries, incoming);
    persist(cache.bucket);
  }

  async function clear(): Promise<void> {
    generation += 1;
    entries = [];
    opening = null;
    await writes;
    if (deps.storage !== null) await deps.storage.delete(AUDIO_CACHE_NAME);
  }

  return {
    ready: async () => {
      await opened();
    },
    has: (trackId) => entries.some((entry) => entry.trackId === trackId),
    open,
    fill,
    clear,
  };
}
