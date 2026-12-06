import { describe, expect, it } from 'vitest';
import { createAudioStore } from '@features/playback/adapters/storage/audioStore';
import type {
  AudioCacheBucket,
  AudioCacheStorage,
} from '@features/playback/adapters/storage/audioStore';

const QUOTA_BYTES = 1000;
const ROOMY_QUOTA_BYTES = 100_000;
const TRACK_BYTES = 40;

interface Memory {
  readonly storage: AudioCacheStorage;
  readonly bodies: Map<string, Blob>;
  readonly created: string[];
  readonly revoked: string[];
  failNextPut: Error | null;
  deletedBuckets: number;
}

function memoryOf(): Memory {
  const bodies = new Map<string, Blob>();
  const memory: Memory = {
    bodies,
    created: [],
    revoked: [],
    failNextPut: null,
    deletedBuckets: 0,
    storage: {
      open: () =>
        Promise.resolve<AudioCacheBucket>({
          match: async (key) => {
            const body = bodies.get(key);
            return body === undefined ? undefined : new Response(body);
          },
          put: async (key, response) => {
            if (memory.failNextPut !== null) {
              const failure = memory.failNextPut;
              memory.failNextPut = null;
              throw failure;
            }
            bodies.set(key, await response.blob());
          },
          delete: (key) => Promise.resolve(bodies.delete(key)),
        }),
      delete: () => {
        bodies.clear();
        memory.deletedBuckets += 1;
        return Promise.resolve(true);
      },
    },
  };
  return memory;
}

interface FakeClock {
  at: number;
}

function storeOver(memory: Memory, clock: FakeClock, quota = QUOTA_BYTES) {
  return createAudioStore({
    storage: memory.storage,
    streamUrl: (trackId) => `https://api.example/v1/tracks/${trackId}/audio`,
    fetchAudio: () =>
      Promise.resolve(
        new Response(new Uint8Array(TRACK_BYTES), { headers: { 'Content-Type': 'audio/mp4' } }),
      ),
    objectUrls: {
      create: () => {
        memory.created.push('blob');
        return `blob:${String(memory.created.length)}`;
      },
      revoke: (url) => {
        memory.revoked.push(url);
      },
    },
    quotaBytes: () => Promise.resolve(quota),
    now: () => clock.at,
  });
}

describe('the local audio cache', () => {
  it('keeps a filled track and opens it as an object url that is revoked on release', async () => {
    const memory = memoryOf();
    const store = storeOver(memory, { at: 1 });
    await store.ready();

    await store.fill('a', new AbortController().signal);
    expect(store.has('a')).toBe(true);

    const opened = await store.open('a');
    expect(opened?.url).toBe('blob:1');
    opened?.release();
    expect(memory.revoked).toEqual(['blob:1']);
  });

  it('drops the least recently used track when the cap would be passed', async () => {
    const memory = memoryOf();
    const clock = { at: 1 };
    const store = storeOver(memory, clock);
    await store.ready();

    await store.fill('a', new AbortController().signal);
    clock.at = 2;
    await store.fill('b', new AbortController().signal);
    clock.at = 3;
    const touchedA = await store.open('a');
    touchedA?.release();
    clock.at = 4;
    await store.fill('c', new AbortController().signal);

    expect([store.has('a'), store.has('b'), store.has('c')]).toEqual([true, false, true]);
  });

  it('frees half the cache and tries again when the browser says the quota is full', async () => {
    const memory = memoryOf();
    const clock = { at: 1 };
    const store = storeOver(memory, clock, ROOMY_QUOTA_BYTES);
    await store.ready();
    await store.fill('a', new AbortController().signal);
    clock.at = 2;
    await store.fill('b', new AbortController().signal);

    memory.failNextPut = new DOMException('full', 'QuotaExceededError');
    clock.at = 3;
    await store.fill('c', new AbortController().signal);

    expect([store.has('a'), store.has('b'), store.has('c')]).toEqual([false, true, true]);
  });

  it('does not cache what is not audio', async () => {
    const memory = memoryOf();
    const store = createAudioStore({
      storage: memory.storage,
      streamUrl: () => 'https://api.example/x',
      fetchAudio: () =>
        Promise.resolve(new Response('<html>', { headers: { 'Content-Type': 'text/html' } })),
      objectUrls: { create: () => 'blob:x', revoke: () => undefined },
      quotaBytes: () => Promise.resolve(QUOTA_BYTES),
      now: () => 1,
    });
    await store.ready();

    await expect(store.fill('a', new AbortController().signal)).rejects.toThrow('not audio');
    expect(store.has('a')).toBe(false);
  });

  it('forgets every track on clear', async () => {
    const memory = memoryOf();
    const store = storeOver(memory, { at: 1 });
    await store.ready();
    await store.fill('a', new AbortController().signal);

    await store.clear();

    expect(store.has('a')).toBe(false);
    expect(memory.deletedBuckets).toBe(1);
  });

  it('does not report a track as cached when the cache was cleared while it was filling', async () => {
    const memory = memoryOf();
    const store = storeOver(memory, { at: 1 });
    await store.ready();

    const filling = store.fill('a', new AbortController().signal);
    const clearing = store.clear();
    await Promise.all([filling, clearing]);

    expect(store.has('a')).toBe(false);
  });

  it('starts empty and keeps working when the saved index is corrupt', async () => {
    const memory = memoryOf();
    memory.bodies.set('https://altune-audio.invalid/index', new Blob(['not json']));
    const store = storeOver(memory, { at: 1 });

    await store.ready();

    expect(store.has('a')).toBe(false);
    expect(memory.deletedBuckets).toBe(1);
  });

  it('plays without a cache when the browser has no cache storage', async () => {
    const store = createAudioStore({
      storage: null,
      streamUrl: () => 'x',
      fetchAudio: () => Promise.reject(new Error('unused')),
      objectUrls: { create: () => 'blob:x', revoke: () => undefined },
      quotaBytes: () => Promise.resolve(null),
      now: () => 1,
    });

    await store.fill('a', new AbortController().signal);

    expect(store.has('a')).toBe(false);
    expect(await store.open('a')).toBeNull();
  });
});
