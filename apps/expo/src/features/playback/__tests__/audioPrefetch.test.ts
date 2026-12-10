import { testQueue as useQueueStore } from '@testing/fakes/playback/testQueue';
import { posix } from 'path';
import { act, waitFor } from '@testing-library/react-native';
import { addedTracks, trackPlayerDouble, trackPlayerMocks } from '@testing/fakes/trackPlayerDouble';
import { parseJson, unvalidatedTrackId } from '@testing/typedDoubles';

import {
  asTrackId,
  parseTrackId,
  type TrackId,
  trackKey,
  type PlaybackTrack,
} from '@shared/catalog';
import type { PlaybackPort } from '@features/playback/ports/ports';
import {
  MAX_PREFETCH_FILE_BYTES,
  cacheDir,
  findCached,
} from '@features/playback/adapters/native/audioCache';
import {
  evictCached as evictCachedOn,
  prefetchNext as prefetchNextOn,
} from '@features/playback/adapters/native/audioPrefetch';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import {
  resetPlaybackHealth,
  flushPlaybackHealth,
  createMemoryPlaybackPort,
  createTestSession,
  type MemoryPlaybackSeed,
} from '@features/playback/__tests__/fakes';
import { createTestPlaybackHttp } from '@testing/test/api';
import {
  libraryTrack,
  libraryTrackWithId,
  cdnAudioUrls,
} from '@features/playback/__tests__/fixtures';
import { signInTestUser } from '@testing/signInTestUser';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import {
  fileSystemDouble,
  type DownloadOptions,
  type DownloadTarget,
  type DownloadedFile,
} from '@testing/fakes/files/expoFileSystemDouble';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES } from '@testing/eventRoutes';

const __fs = fileSystemDouble;

const PREFETCH_STALL_TIMEOUT_MS = 15_000;
const DOWNLOAD_ATTEMPTS_AFTER_A_TIMEOUT = 2;
const FILE_URI_SCHEME_PATTERN = /^file:\/\//;
const LONG_FLUSH_TURNS = 50;
const SHORT_FLUSH_TURNS = 20;
const PROGRESS_REPORTS = 5;
const BYTES_PER_KIB = 1024;
const TOTAL_KIB = 10;
const SKIP_TARGET_INDEX = 3;
const FAR_SKIP_INDEX = 6;
const TOO_LONG_TRACK_ID_LENGTH = 129;

interface Deferred {
  promise: Promise<void>;
  resolve: () => void;
}

let session: NativeSession;

function prefetchNext(activeIndex: number): Promise<void> {
  return prefetchNextOn(session, useQueueStore, activeIndex);
}

beforeEach(async () => {
  await signInTestUser();
  session = createTestSession(createTestPlaybackHttp({ pinnedUri: () => undefined }));
});

const UPCOMING_IDS = ['t0', 't1', 't2', 't3', 't4', 't5', 't6', 't7'];

function installMemoryPort(
  seed: MemoryPlaybackSeed = { audioUrls: cdnAudioUrls(UPCOMING_IDS) },
  override: Partial<PlaybackPort> = {},
): PlaybackPort {
  const fake = { ...createMemoryPlaybackPort(seed), ...override };
  session = createTestSession(fake);
  return fake;
}

function evictCached(trackId: TrackId): void {
  evictCachedOn(session, trackId);
}

function wasSwappedToLocal(trackId: TrackId): boolean {
  return session.swaps.has(trackId);
}

function forgetAllSwaps(): void {
  session.swaps.clear();
}

const nativePlayer = trackPlayerMocks;
const STUBBED_PLAYER_METHODS = ['add', 'getQueue', 'load', 'remove'] as const;
const defaultPlayerImpls = new Map(
  STUBBED_PLAYER_METHODS.map((name) => [name, nativePlayer[name]!.getMockImplementation()]),
);

function restorePlayerDefault(name: (typeof STUBBED_PLAYER_METHODS)[number]): void {
  nativePlayer[name]!.mockReset().mockImplementation(defaultPlayerImpls.get(name));
}

beforeEach(() => {
  for (const name of STUBBED_PLAYER_METHODS) restorePlayerDefault(name);
});

describe('bounded downloads', () => {
  const player = trackPlayerMocks;

  const CACHE_DIR_URI = 'file:///cache/audio-prefetch';

  function cachedNames(): string[] {
    return Object.keys(__fs.allFiles())
      .map((uri) => uri.slice(CACHE_DIR_URI.length + 1))
      .sort();
  }

  async function flushMicrotasks(): Promise<void> {
    for (let i = 0; i < LONG_FLUSH_TURNS; i++) await Promise.resolve();
  }

  function stallForever(started: string[], signals: AbortSignal[] = []) {
    return (_url: string, dest: DownloadTarget, options?: DownloadOptions) => {
      __fs.seedFile(dest.uri, 'partial');
      started.push(dest.uri);
      if (options?.signal) signals.push(options.signal);
      return new Promise<DownloadedFile>(() => {});
    };
  }

  function trackSettled(run: Promise<void>): () => boolean {
    let settled = false;
    void run.then(() => {
      settled = true;
    });
    return () => settled;
  }

  beforeEach(() => {
    forgetAllSwaps();
    useQueueStore.getState().clearQueue();
    installMemoryPort();
  });

  afterEach(async () => {
    useQueueStore.getState().clearQueue();
    await prefetchNext(0);
    await flushMicrotasks();
    jest.useRealTimers();
    jest.restoreAllMocks();
  });

  describe('prefetchNext — stalled download', () => {
    it('times out, clears the in-flight marker and removes the partial file', async () => {
      jest.useFakeTimers();
      const active = libraryTrackWithId('t0');
      const next = libraryTrackWithId('t1');
      useQueueStore.getState().loadQueue([active, next], 0, null);
      player.getQueue.mockResolvedValue([{ id: trackKey(active) }, { id: trackKey(next) }]);

      const started: string[] = [];
      __fs.scriptNextDownload(stallForever(started));

      const settled = trackSettled(prefetchNext(0));
      await flushMicrotasks();
      expect(started).toHaveLength(1);

      jest.advanceTimersByTime(PREFETCH_STALL_TIMEOUT_MS);
      await flushMicrotasks();

      expect(settled()).toBe(true);
      expect(cachedNames()).toEqual([]);

      await prefetchNext(0);
      expect(__fs.downloads()).toHaveLength(DOWNLOAD_ATTEMPTS_AFTER_A_TIMEOUT);
      expect(cachedNames()).toEqual(['t1.v1.mp3']);
      expect(wasSwappedToLocal(asTrackId('t1'))).toBe(true);
    });

    it('does not time out a slow download that keeps making progress', async () => {
      jest.useFakeTimers();
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);
      player.getQueue.mockResolvedValue([]);

      let progress: DownloadOptions['onProgress'];
      let finish!: () => void;
      let signal: AbortSignal | undefined;
      __fs.scriptNextDownload((_url, dest, options) => {
        progress = options?.onProgress;
        signal = options?.signal;
        return new Promise((resolve) => {
          finish = () => {
            __fs.seedFile(dest.uri, 'done');
            resolve({ uri: dest.uri });
          };
        });
      });

      const settled = trackSettled(prefetchNext(0));
      await flushMicrotasks();
      for (let i = 1; i <= PROGRESS_REPORTS; i++) {
        jest.advanceTimersByTime(PREFETCH_STALL_TIMEOUT_MS - 1);
        progress?.({ bytesWritten: i * BYTES_PER_KIB, totalBytes: TOTAL_KIB * BYTES_PER_KIB });
      }
      expect(signal?.aborted).toBe(false);

      finish();
      await flushMicrotasks();
      expect(settled()).toBe(true);
      expect(cachedNames()).toEqual(['t1.v1.mp3']);
    });
  });

  describe('prefetchNext — superseded download', () => {
    it('cancels the download of a track skipped past before it finished', async () => {
      const ids = ['t0', 't1', 't2', 't3'];
      useQueueStore.getState().loadQueue(ids.map(libraryTrackWithId), 0, null);
      player.getQueue.mockResolvedValue(
        ids.map((id) => ({ id: trackKey(libraryTrackWithId(id)) })),
      );

      const started: string[] = [];
      const signals: AbortSignal[] = [];
      __fs.scriptNextDownload(stallForever(started, signals));

      const settled = trackSettled(prefetchNext(0));
      await flushMicrotasks();
      expect(started).toEqual([`${CACHE_DIR_URI}/t1.v1.mp3.part`]);

      useQueueStore.getState().skipToIndex(1);
      await prefetchNext(1);
      await flushMicrotasks();

      expect(signals[0]?.aborted).toBe(true);
      expect(settled()).toBe(true);
      expect(cachedNames()).toEqual(['t2.v1.mp3']);
      expect(wasSwappedToLocal(asTrackId('t1'))).toBe(false);
      expect(wasSwappedToLocal(asTrackId('t2'))).toBe(true);
    });

    it('leaves the download running when the same track is still next', async () => {
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);
      player.getQueue.mockResolvedValue([]);

      const started: string[] = [];
      const signals: AbortSignal[] = [];
      __fs.scriptDownloads(stallForever(started, signals));

      void prefetchNext(0);
      await flushMicrotasks();
      await prefetchNext(0);

      expect(__fs.downloads()).toHaveLength(1);
      expect(signals[0]?.aborted).toBe(false);
    });
  });

  describe('prefetchNext — oversized download', () => {
    it('abandons a download that grows past the per-file byte cap', async () => {
      const active = libraryTrackWithId('t0');
      const next = libraryTrackWithId('t1');
      useQueueStore.getState().loadQueue([active, next], 0, null);
      player.getQueue.mockResolvedValue([{ id: trackKey(active) }, { id: trackKey(next) }]);

      const signals: AbortSignal[] = [];
      __fs.scriptNextDownload((_url, dest, options) => {
        __fs.seedFile(dest.uri, 'partial');
        if (options?.signal) signals.push(options.signal);
        options?.onProgress?.({ bytesWritten: MAX_PREFETCH_FILE_BYTES + 1, totalBytes: -1 });
        return new Promise(() => {});
      });

      await prefetchNext(0);

      expect(signals[0]?.aborted).toBe(true);
      expect(cachedNames()).toEqual([]);
      expect(player.add).not.toHaveBeenCalled();
      expect(wasSwappedToLocal(asTrackId('t1'))).toBe(false);
    });
  });
});

describe('eviction', () => {
  const player = trackPlayerMocks;

  const CACHE_DIR_URI = 'file:///cache/audio-prefetch';

  function nativeUrlOf(track: PlaybackTrack): string | undefined {
    const writes = addedTracks().filter((native) => native.id === trackKey(track));
    return writes.at(-1)?.url;
  }

  function cachedNames(): string[] {
    return Object.keys(__fs.allFiles())
      .map((uri) => uri.slice(CACHE_DIR_URI.length + 1))
      .sort();
  }

  function deferred(): Deferred {
    let resolve!: () => void;
    const promise = new Promise<void>((r) => {
      resolve = r;
    });
    return { promise, resolve };
  }

  const ids = ['t0', 't1', 't2', 't3', 't4', 't5', 't6', 't7'];

  beforeEach(() => {
    forgetAllSwaps();
    useQueueStore.getState().clearQueue();
    installMemoryPort();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  describe('prefetchNext — cache-hit eviction uses fresh queue state', () => {
    it('does not evict the new window when the active track advances during the url fetch', async () => {
      useQueueStore.getState().loadQueue(ids.map(libraryTrackWithId), 0, null);
      for (const id of ids) __fs.seedFile(`${CACHE_DIR_URI}/${id}.v1.mp3`, id);
      player.getQueue.mockResolvedValue([]);

      const fake = createMemoryPlaybackPort({ audioUrls: cdnAudioUrls(UPCOMING_IDS) });
      let advanced = false;
      installMemoryPort(undefined, {
        fetchAudioUrls: async (trackIds) => {
          if (!advanced) {
            advanced = true;
            useQueueStore.getState().skipToIndex(SKIP_TARGET_INDEX);
          }
          return fake.fetchAudioUrls(trackIds);
        },
      });

      await prefetchNext(0);

      expect(cachedNames()).toEqual([
        't2.v1.mp3',
        't3.v1.mp3',
        't4.v1.mp3',
        't5.v1.mp3',
        't6.v1.mp3',
        't7.v1.mp3',
      ]);
    });
  });

  describe('prefetchNext — invalidation racing an in-flight download', () => {
    it('neither keeps nor swaps in a download whose track was invalidated mid-flight', async () => {
      const active = libraryTrackWithId('t0');
      const next = libraryTrackWithId('t1');
      useQueueStore.getState().loadQueue([active, next], 0, null);
      player.getQueue.mockResolvedValue([{ id: trackKey(active) }, { id: trackKey(next) }]);

      const gate = deferred();
      const started = deferred();
      __fs.scriptDownloads(async (url, dest, options) => {
        started.resolve();
        await gate.promise;
        return __fs.completeDownload(url, dest, options);
      });

      const run = prefetchNext(0);
      await started.promise;
      evictCached(asTrackId('t1'));
      gate.resolve();
      await run;

      expect(cachedNames()).toEqual([]);
      expect(player.add).not.toHaveBeenCalled();
      expect(wasSwappedToLocal(asTrackId('t1'))).toBe(false);
    });

    it('removes a partial file left by a download that fails after the track was invalidated', async () => {
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      const gate = deferred();
      const started = deferred();
      __fs.scriptDownloads(async (_url, dest) => {
        __fs.seedFile(dest.uri, 'partial');
        started.resolve();
        await gate.promise;
        throw new Error('connection reset');
      });

      const run = prefetchNext(0);
      await started.promise;
      evictCached(asTrackId('t1'));
      gate.resolve();
      await run;

      expect(cachedNames()).toEqual([]);
    });

    it('still deletes a track cached files right away when nothing is downloading it', () => {
      __fs.seedFile(`${CACHE_DIR_URI}/t1.v1.mp3`, 'a');

      evictCached(asTrackId('t1'));

      expect(cachedNames()).toEqual([]);
    });

    it('a later prefetch of the invalidated track downloads and swaps normally', async () => {
      const active = libraryTrackWithId('t0');
      const next = libraryTrackWithId('t1');
      useQueueStore.getState().loadQueue([active, next], 0, null);
      player.getQueue.mockResolvedValue([{ id: trackKey(active) }, { id: trackKey(next) }]);

      const gate = deferred();
      const started = deferred();
      __fs.scriptNextDownload(async (url, dest, options) => {
        started.resolve();
        await gate.promise;
        return __fs.completeDownload(url, dest, options);
      });

      const run = prefetchNext(0);
      await started.promise;
      evictCached(asTrackId('t1'));
      gate.resolve();
      await run;

      await prefetchNext(0);

      expect(cachedNames()).toEqual(['t1.v1.mp3']);
      expect(wasSwappedToLocal(asTrackId('t1'))).toBe(true);
    });
  });

  describe('the swapped-to-local set against the routine eviction pass', () => {
    it('keeps the entry for a track whose file the window pass dropped under its native slot', async () => {
      const queue = ids.map(libraryTrackWithId);
      useQueueStore.getState().loadQueue(queue, 0, null);
      player.getQueue.mockResolvedValue(queue.map((t) => ({ id: trackKey(t) })));
      await prefetchNext(0);
      const swappedSlotUrl = nativeUrlOf(queue[1]!);

      useQueueStore.getState().skipToIndex(FAR_SKIP_INDEX);
      await prefetchNext(FAR_SKIP_INDEX);

      expect(swappedSlotUrl).toBe(`${CACHE_DIR_URI}/t1.v1.mp3`);
      expect(cachedNames()).not.toContain('t1.v1.mp3');
      expect(nativeUrlOf(queue[1]!)).toBe(swappedSlotUrl);
      expect(wasSwappedToLocal(asTrackId('t1'))).toBe(true);
    });
  });
});

describe('moving a finished download into the cache', () => {
  describe('prefetchNext cache move failure', () => {
    it('is traced as the download stage', async () => {
      forgetAllSwaps();
      useQueueStore.getState().clearQueue();
      installMemoryPort();
      const logged = recordLogs();
      __fs.failNext('move', new Error('no cache dir'));
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await prefetchNext(0);

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        expect.objectContaining({ stage: 'download', trackId: 't1' }),
      ]);
    });
  });
});

describe('failure trace', () => {
  const player = trackPlayerMocks;
  const __player = trackPlayerDouble;

  let logged: RecordedLogs;

  beforeEach(() => {
    forgetAllSwaps();
    useQueueStore.getState().clearQueue();
    installMemoryPort();
    player.getQueue.mockResolvedValue([]);
    logged = recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  describe('prefetchNext — failure trace', () => {
    it('logs the track and stage when fetchAudioUrls throws', async () => {
      const boom = new Error('network down');
      installMemoryPort(undefined, { fetchAudioUrls: () => Promise.reject(boom) });
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await expect(prefetchNext(0)).resolves.toBeUndefined();

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        {
          stage: 'resolve',
          trackId: 't1',
          error: { kind: 'unknown', message: 'network down' },
        },
      ]);
    });

    it('logs a download that fails on its own (e.g. disk full)', async () => {
      const diskFull = new Error('ENOSPC');
      __fs.failNext('download', diskFull);
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await prefetchNext(0);

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        {
          stage: 'download',
          trackId: 't1',
          error: { kind: 'unknown', message: 'ENOSPC' },
        },
      ]);
    });

    it('logs a download abandoned for growing past the byte cap, with the cause', async () => {
      __fs.scriptNextDownload((_url, _dest, options) => {
        options?.onProgress?.({ bytesWritten: MAX_PREFETCH_FILE_BYTES + 1, totalBytes: -1 });
        return new Promise<DownloadedFile>(() => {});
      });
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await prefetchNext(0);

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        {
          stage: 'download',
          trackId: 't1',
          error: { kind: 'unknown', message: 'prefetch download aborted: oversized' },
        },
      ]);
    });

    it('logs the swap stage when removing the upcoming native slot fails', async () => {
      const boom = new Error('native remove failed');
      const [active, next] = [libraryTrackWithId('t0'), libraryTrackWithId('t1')];
      useQueueStore.getState().loadQueue([active, next], 0, null);
      player.getQueue.mockResolvedValue([{ id: trackKey(active) }, { id: trackKey(next) }]);
      __player.failNext('remove', boom);

      await prefetchNext(0);

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        {
          stage: 'swap',
          trackId: 't1',
          error: { kind: 'unknown', message: 'native remove failed' },
        },
      ]);
    });

    it('stays quiet when a download is superseded by a skip', async () => {
      useQueueStore.getState().loadQueue(['t0', 't1', 't2', 't3'].map(libraryTrackWithId), 0, null);
      __fs.scriptNextDownload(() => new Promise<DownloadedFile>(() => {}));

      const first = prefetchNext(0);
      for (let i = 0; i < SHORT_FLUSH_TURNS; i++) await Promise.resolve();
      useQueueStore.getState().skipToIndex(1);
      await prefetchNext(1);
      await first;

      expect(logged.warnings).not.toContainEqual(['[playback] prefetch failed', expect.anything()]);
    });

    it('stays quiet on a successful prefetch', async () => {
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await prefetchNext(0);

      expect(logged.warnings).toEqual([]);
    });
  });

  describe('failure traces — a presigned URL never reaches the log', () => {
    const SIGNED_URL =
      'https://audio.altune.example/tracks/t1.m4a?X-Amz-Signature=deadbeefcafe&token=s3cr3t-token';

    function everythingLogged(): string {
      return logged.text();
    }

    it('redacts the signed URL a failed download names', async () => {
      __fs.failNext('download', new Error(`Unable to open ${SIGNED_URL} (403)`));
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await prefetchNext(0);

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        {
          stage: 'download',
          trackId: 't1',
          error: { kind: 'unknown', message: 'Unable to open [redacted url] (403)' },
        },
      ]);
      expect(everythingLogged()).not.toContain('deadbeefcafe');
    });

    it('redacts a rejection thrown as a bare string', async () => {
      __fs.failNext('download', `download of ${SIGNED_URL} failed`);
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await prefetchNext(0);

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        {
          stage: 'download',
          trackId: 't1',
          error: { kind: 'unknown', message: 'download of [redacted url] failed' },
        },
      ]);
      expect(everythingLogged()).not.toContain('deadbeefcafe');
    });

    it('logs only the type of a rejection that is not an Error, never its fields', async () => {
      __fs.failNext('download', { requestUrl: SIGNED_URL });
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

      await prefetchNext(0);

      expect(logged.warnings).toContainEqual([
        '[playback] prefetch failed',
        {
          stage: 'download',
          trackId: 't1',
          error: { kind: 'unknown', message: 'non-Error rejection: object' },
        },
      ]);
      expect(everythingLogged()).not.toContain('deadbeefcafe');
    });
  });
});

describe('cache path containment', () => {
  const { __http } = require('@testing/doubles/fetch.js');

  function libraryTrackWithId(trackId: string): PlaybackTrack {
    return libraryTrack({ source: { kind: 'library', trackId: unvalidatedTrackId(trackId) } });
  }

  function normalizedPath(uri: string): string {
    return posix.normalize(uri.replace(FILE_URI_SCHEME_PATTERN, ''));
  }

  async function prefetchSecondTrack(trackId: string, version = 'v1'): Promise<string[]> {
    useQueueStore
      .getState()
      .loadQueue([libraryTrackWithId('active'), libraryTrackWithId(trackId)], 0, null);
    __http.reply('POST /v1/audio-urls', {
      json: { urls: [{ track_id: trackId, url: 'https://cdn.example/a.mp3', version }] },
    });
    await prefetchNext(0);
    return Object.keys(__fs.allFiles());
  }

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
  });

  describe('prefetchNext — cache path containment', () => {
    it('downloads a well-formed track id into the cache directory', async () => {
      const files = await prefetchSecondTrack('0b7c9a4e-1f2d-4c3b-9a8e-7d6f5e4c3b2a');

      expect(files).toEqual([`${cacheDir().uri}/0b7c9a4e-1f2d-4c3b-9a8e-7d6f5e4c3b2a.v1.mp3`]);
    });

    it.each(['../../../document/evil', '..', 'a/../../b'])(
      'keeps every written file inside cacheDir() for trackId %p',
      async (trackId) => {
        const files = await prefetchSecondTrack(trackId);

        const root = `${normalizedPath(cacheDir().uri)}/`;
        for (const uri of files) expect(normalizedPath(uri).startsWith(root)).toBe(true);
        expect(files).toEqual([]);
      },
    );

    it('rejects a server-supplied version carrying path syntax', async () => {
      const files = await prefetchSecondTrack('trk-2', '../../../document/evil');

      expect(files).toEqual([]);
    });
  });

  describe('parseTrackId', () => {
    it('accepts a UUID and the opaque token ids the client already uses', () => {
      expect(parseTrackId('0b7c9a4e-1f2d-4c3b-9a8e-7d6f5e4c3b2a')).toEqual({
        ok: true,
        value: '0b7c9a4e-1f2d-4c3b-9a8e-7d6f5e4c3b2a',
      });
      expect(parseTrackId('trk_42').ok).toBe(true);
    });

    it.each([
      '',
      '../x',
      'a/b',
      'a?b',
      'a#b',
      'a%2Fb',
      'a.b',
      'x'.repeat(TOO_LONG_TRACK_ID_LENGTH),
    ])('rejects %p with a typed failure', (value) => {
      expect(parseTrackId(value)).toEqual({
        ok: false,
        error: { kind: 'invalid-track-id', value },
      });
    });
  });
});

describe('a download left unfinished by a killed app', () => {
  const player = trackPlayerMocks;

  const CACHE_DIR_URI = 'file:///cache/audio-prefetch';
  const FINAL_URI = `${CACHE_DIR_URI}/t1.v1.mp3`;
  const LEFTOVER_URI = `${CACHE_DIR_URI}/t1.v1.mp3.part`;

  interface NativeEntry {
    id: string;
    url: string;
  }

  function cachedNames(): string[] {
    return Object.keys(__fs.allFiles())
      .map((uri) => uri.slice(CACHE_DIR_URI.length + 1))
      .sort();
  }

  function modelNativeQueue(tracks: readonly PlaybackTrack[]): NativeEntry[] {
    const queue: NativeEntry[] = tracks.map((t) => ({
      id: trackKey(t),
      url: `https://stream.example/${t.title}`,
    }));
    player.getQueue.mockImplementation(async () => [...queue]);
    player.remove.mockImplementation(async (index: number) => {
      queue.splice(index, 1);
    });
    player.add.mockImplementation(async (entry: NativeEntry, index: number) => {
      queue.splice(index, 0, entry);
    });
    return queue;
  }

  function loadNextTrackQueue(): NativeEntry[] {
    const tracks = [libraryTrackWithId('t0'), libraryTrackWithId('t1')];
    useQueueStore.getState().loadQueue(tracks, 0, null);
    return modelNativeQueue(tracks);
  }

  async function flushMicrotasks(): Promise<void> {
    for (let i = 0; i < SHORT_FLUSH_TURNS; i++) await Promise.resolve();
  }

  beforeEach(() => {
    forgetAllSwaps();
    useQueueStore.getState().clearQueue();
    installMemoryPort();
    recordLogs();
  });

  afterEach(async () => {
    useQueueStore.getState().clearQueue();
    await prefetchNext(0);
    await flushMicrotasks();
    jest.restoreAllMocks();
    for (const name of ['getQueue', 'remove', 'add'] as const) restorePlayerDefault(name);
  });

  describe('prefetchNext — download under a temporary name', () => {
    it('never swaps a leftover partial in: it downloads afresh and swaps the finished file', async () => {
      const queue = loadNextTrackQueue();
      __fs.seedFile(LEFTOVER_URI, 'trunc');

      await prefetchNext(0);

      expect(queue.map((entry) => entry.url)).toContain(FINAL_URI);
      expect(queue.map((entry) => entry.url)).not.toContain(LEFTOVER_URI);
      expect(__fs.readFile(FINAL_URI)).toBe('downloaded:https://cdn.example/t1.mp3');
      expect(cachedNames()).toEqual(['t1.v1.mp3']);
    });

    it('holds no file under the finished name while the download is still running', async () => {
      loadNextTrackQueue();
      __fs.scriptNextDownload((_url, dest) => {
        __fs.seedFile(dest.uri, 'partial');
        return new Promise<DownloadedFile>(() => {});
      });

      void prefetchNext(0);
      await flushMicrotasks();

      expect(findCached(asTrackId('t1'), 'v1')).toBeNull();
      expect(cachedNames()).toEqual(['t1.v1.mp3.part']);
    });

    it('leaves the track streaming and no file behind when the rename fails', async () => {
      const queue = loadNextTrackQueue();
      __fs.failNext('move', new Error('EXDEV: rename failed'));

      await prefetchNext(0);

      expect(cachedNames()).toEqual([]);
      expect(queue.map((entry) => entry.url)).not.toContain(FINAL_URI);
      expect(wasSwappedToLocal(asTrackId('t1'))).toBe(false);
    });
  });
});

describe('prefetch health tally', () => {
  const player = trackPlayerMocks;
  const { __http } = require('@testing/doubles/fetch.js');
  const HEALTH_ROUTE = EVENT_ROUTES;
  const HTTP_ACCEPTED = 202;

  async function tally(): Promise<Record<string, number>> {
    flushPlaybackHealth();
    await waitFor(() => expect(__http.countFor(HEALTH_ROUTE)).toBe(1));
    const { payload } = parseJson<{ payload: Record<string, number> }>(__http.last().body);
    return payload;
  }

  async function prefetchWithUpcomingSlot(): Promise<void> {
    const [active, next] = [libraryTrackWithId('t0'), libraryTrackWithId('t1')];
    useQueueStore.getState().loadQueue([active, next], 0, null);
    player.getQueue.mockResolvedValue([{ id: trackKey(active) }, { id: trackKey(next) }]);
    await prefetchNext(0);
  }

  beforeEach(() => {
    forgetAllSwaps();
    resetPlaybackHealth();
    useQueueStore.getState().clearQueue();
    __http.reply(HEALTH_ROUTE, { status: HTTP_ACCEPTED });
    installMemoryPort();
    recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  describe('prefetchNext — swap outcome tally', () => {
    it('counts one prefetch_ok when the downloaded file is swapped in', async () => {
      await prefetchWithUpcomingSlot();

      expect(await tally()).toMatchObject({ prefetch_ok: 1, prefetch_failed_swap: 0 });
    });

    it('counts no prefetch_ok when the upcoming slot is gone', async () => {
      useQueueStore
        .getState()
        .loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);
      player.getQueue.mockResolvedValue([]);

      await prefetchNext(0);

      flushPlaybackHealth();
      await act(async () => {
        await flushPromises();
      });

      expect(__http.countFor(HEALTH_ROUTE)).toBe(0);
    });

    it('counts a failed swap when the local add fails and it falls back to streaming', async () => {
      player.add.mockRejectedValueOnce(new Error('local add failed'));

      await prefetchWithUpcomingSlot();

      expect(await tally()).toMatchObject({ prefetch_ok: 0, prefetch_failed_swap: 1 });
    });

    it('counts a failed swap when the streaming add fails too', async () => {
      player.add.mockRejectedValueOnce(new Error('local add failed'));
      player.add.mockRejectedValueOnce(new Error('streaming add failed'));

      await prefetchWithUpcomingSlot();

      expect(await tally()).toMatchObject({ prefetch_ok: 0, prefetch_failed_swap: 1 });
    });
  });
});

describe('playback port wiring', () => {
  describe('against the memory port', () => {
    const player = trackPlayerMocks;

    function queueOf(ids: readonly string[]): void {
      const tracks = ids.map((id) =>
        libraryTrack({ source: { kind: 'library', trackId: asTrackId(id) } }),
      );
      useQueueStore.getState().loadQueue(tracks, 0, null);
      player.getQueue.mockResolvedValue(tracks.map((t) => ({ id: trackKey(t) })));
    }

    beforeEach(() => {
      forgetAllSwaps();
      useQueueStore.getState().clearQueue();
      player.add.mockClear();
    });

    afterEach(() => {
      useQueueStore.getState().clearQueue();
    });

    it('prefetches nothing from a fake seeded with no audio urls', async () => {
      installMemoryPort({ audioUrls: {} });
      queueOf(['p0', 'p1']);

      await prefetchNext(0);

      expect(__fs.allFiles()).toEqual({});
      expect(player.add).not.toHaveBeenCalled();
      expect(wasSwappedToLocal(asTrackId('p1'))).toBe(false);
    });
  });
});
