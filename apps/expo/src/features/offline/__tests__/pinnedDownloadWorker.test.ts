import { fileSystemDouble } from '@testing/fakes/files/expoFileSystemDouble';
import { parseJson } from '@testing/typedDoubles';

import { ApiError, NetworkError } from '@shared/failure';
import {
  createMemoryFileStore,
  type MemoryFileStore,
} from '@testing/fakes/files/inMemoryFileStore';

import { runDownloadQueue } from '@features/offline/shell/pinnedDownloadWorker';
import { createPinnedFiles } from '@features/offline/adapters/storage/pinnedFiles';
import { createPinnedIndex } from '@features/offline/adapters/storage/pinnedIndex';
import { createMemoryOfflinePort } from '@features/offline/__tests__/memoryOfflinePort';
import type { PinnedEntry } from '@features/offline/core/pinned/entry';
import type { OfflinePort } from '@features/offline/ports/ports';
import { signInTestUser } from '@testing/signInTestUser';
import { asTrackId, type TrackId } from '@shared/catalog';
import { deviceFileStore } from '@shared/files';
import { testTelemetry } from '@testing/test/services';
import { captureWarnings } from '@testing/fakes/log/inMemoryLogger';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const files = createPinnedFiles(deviceFileStore);
const index = createPinnedIndex(deviceFileStore);
const storage = { files, index };
const { setPinnedFileStore } = files;

const DOWNLOAD_RETRY_BASE_MS = 2_000;
const SETTLE_ROUNDS = 20;
const SECOND_ATTEMPT = 2;
const THIRD_ATTEMPT = 3;
const HALF = 0.5;
const LONG_ADVANCE_MS = 10_000;
const PAST_LAST_ATTEMPT_MS = 30_000;
const BACKOFF_ELAPSED_FACTOR = 4;
const LONG_BACKOFF_FACTOR = 10;
const SERVICE_UNAVAILABLE_STATUS = 503;
const NOT_FOUND_STATUS = 404;
function noJitter(): number {
  return 0;
}
function running(): boolean {
  return false;
}
const PIN_DOWNLOAD_TIMEOUT_MS = 120_000;
const MIN_FREE_BYTES = 536_870_912;

const { __http } = require('@testing/doubles/fetch.js');
const EVENTS_ROUTE = EVENT_ROUTES;

const seededUrls: Record<string, { url: string; version: string }> = {};
const memoryPort = createMemoryOfflinePort({ urls: seededUrls });
const fetchAudioUrlsMock = jest.fn(memoryPort.fetchAudioUrls);
const port: OfflinePort = { fetchAudioUrls: fetchAudioUrlsMock };

const __fs = fileSystemDouble;

const INDEX_URI = 'file:///document/offline/pinned.json';

interface State {
  entries: Record<string, PinnedEntry>;
  queue: readonly TrackId[];
  isWorking: boolean;
}
type Update = Partial<State> | ((s: State) => Partial<State>);

beforeEach(() => {
  __fs.reset();
  for (const trackId of Object.keys(seededUrls)) delete seededUrls[trackId];
  fetchAudioUrlsMock.mockReset().mockImplementation(memoryPort.fetchAudioUrls);
});

describe('runDownloadQueue', () => {
  it('never re-creates an entry that is removed between the worker reading and writing it', async () => {
    let state: State = {
      entries: { t1: { trackId: asTrackId('t1'), status: 'queued' } },
      queue: [asTrackId('t1')],
      isWorking: false,
    };
    function get(): State {
      return state;
    }
    let updaters = 0;
    function set(update: Update): void {
      if (typeof update !== 'function') {
        state = { ...state, ...update };
        return;
      }
      updaters += 1;
      if (updaters === SECOND_ATTEMPT) state = { ...state, entries: {} };
      state = { ...state, ...update(state) };
    }

    await runDownloadQueue(set, get, port, Math.random, running, storage, testTelemetry);

    expect(state.entries).toEqual({});
    expect(state.queue).toEqual([]);
    expect(state.isWorking).toBe(false);
    expect(__fs.readFile(INDEX_URI)).toBeUndefined();
  });
});

function queuedTrack(trackId: TrackId) {
  let state: State = {
    entries: { [trackId]: { trackId, status: 'queued' } },
    queue: [trackId],
    isWorking: false,
  };
  return {
    get: (): State => state,
    set: (update: Update): void => {
      state = { ...state, ...(typeof update === 'function' ? update(state) : update) };
    },
    get entry(): PinnedEntry | undefined {
      return state.entries[trackId];
    },
    unpin: (): void => {
      state = { ...state, entries: {}, queue: [] };
    },
  };
}

async function settleMicrotasks(rounds = SETTLE_ROUNDS): Promise<void> {
  for (let i = 0; i < rounds; i += 1) {
    await Promise.resolve();
  }
}

function signedUrl(trackId: string): string {
  return `https://cdn.example.com/audio/${trackId}.mp3?sig=secret`;
}

describe('a transient pinned-download failure is retried before the track is failed', () => {
  let store: MemoryFileStore;
  let warn: jest.Mock;

  beforeEach(() => {
    store = createMemoryFileStore();
    setPinnedFileStore(store);
    warn = captureWarnings();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
    setPinnedFileStore();
  });

  it('stays quiet and stops retrying when it is stopped while a failed download waits to retry', async () => {
    fetchAudioUrlsMock.mockRejectedValue(new NetworkError('transport', 'the API is unreachable'));
    const track = queuedTrack(asTrackId('t1'));
    let stopped = false;

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      () => stopped,
      storage,
      testTelemetry,
    );
    await settleMicrotasks();
    await jest.advanceTimersByTimeAsync(0);
    warn.mockClear();
    stopped = true;
    await jest.advanceTimersByTimeAsync(PIN_DOWNLOAD_TIMEOUT_MS);
    await drained;

    expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(1);
    expect(warn).not.toHaveBeenCalled();
  });

  it('stays quiet when it is stopped while a download is in flight and then fails', async () => {
    let failTheFetch: (error: Error) => void = noJitter;
    fetchAudioUrlsMock.mockImplementation(
      () =>
        new Promise((_resolve, reject) => {
          failTheFetch = reject;
        }),
    );
    const track = queuedTrack(asTrackId('t1'));
    let stopped = false;

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      () => stopped,
      storage,
      testTelemetry,
    );
    await settleMicrotasks();
    stopped = true;
    failTheFetch(new NetworkError('transport', 'the API is unreachable'));
    await drained;

    expect(warn).not.toHaveBeenCalled();
    expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(1);
  });

  it('reattempts a dropped connection twice on a doubling backoff before marking the entry failed', async () => {
    fetchAudioUrlsMock.mockRejectedValue(new NetworkError('transport', 'the API is unreachable'));
    const track = queuedTrack(asTrackId('t1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await settleMicrotasks();
    expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(1);

    for (const [attempt, wait] of [
      [SECOND_ATTEMPT, DOWNLOAD_RETRY_BASE_MS * HALF],
      [THIRD_ATTEMPT, DOWNLOAD_RETRY_BASE_MS],
    ] as const) {
      await jest.advanceTimersByTimeAsync(wait - 1);
      expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(attempt - 1);
      expect(track.entry?.status).toBe('downloading');
      await jest.advanceTimersByTimeAsync(1);
      expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(attempt);
    }
    await drained;

    expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(THIRD_ATTEMPT);
    expect(track.entry?.status).toBe('failed');
    expect(warn).toHaveBeenCalledWith(
      expect.stringContaining(`retrying in ${DOWNLOAD_RETRY_BASE_MS * HALF}ms`),
      expect.anything(),
    );
  });

  it('ends ready when a transient 5xx clears on a retry, so no re-tap of pin is needed', async () => {
    seededUrls['t1'] = { url: signedUrl('t1'), version: 'v3' };
    fetchAudioUrlsMock.mockRejectedValueOnce(
      new ApiError(SERVICE_UNAVAILABLE_STATUS, 'audio urls unavailable'),
    );
    const track = queuedTrack(asTrackId('t1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await jest.advanceTimersByTimeAsync(DOWNLOAD_RETRY_BASE_MS);
    await drained;

    expect(track.entry).toEqual({
      trackId: 't1',
      status: 'ready',
      uri: 'memory://document/offline-audio/t1.mp3',
      version: 'v3',
    });
    expect(store.files.get('memory://document/offline-audio/t1.mp3')).toContain(signedUrl('t1'));
  });

  it('fails a track on its first attempt when pinned storage is full, without waiting to retry', async () => {
    store.freeBytes = MIN_FREE_BYTES - 1;
    const track = queuedTrack(asTrackId('t1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await settleMicrotasks();

    expect(track.entry?.status).toBe('failed');
    expect(fetchAudioUrlsMock).not.toHaveBeenCalled();
    await drained;
  });

  it('stops retrying a track unpinned during its backoff wait', async () => {
    fetchAudioUrlsMock.mockRejectedValue(new NetworkError('transport', 'the API is unreachable'));
    const track = queuedTrack(asTrackId('t1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await settleMicrotasks();
    track.unpin();
    await jest.advanceTimersByTimeAsync(DOWNLOAD_RETRY_BASE_MS * BACKOFF_ELAPSED_FACTOR);
    await drained;

    expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(1);
    expect(track.get().entries).toEqual({});
  });
});

describe('a failed byte transfer is retried like any other transient failure', () => {
  let store: MemoryFileStore;

  beforeEach(() => {
    __fs.reset();
    seededUrls['t1'] = { url: 'https://cdn.example.com/t1.mp3?sig=x', version: 'v1' };
    store = createMemoryFileStore();
    setPinnedFileStore(store);
    captureWarnings();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
    setPinnedFileStore();
  });

  it('ends ready when a dropped connection clears on the second transfer', async () => {
    const realDownload = store.download;
    let calls = 0;
    store.download = (url, dest, signal) => {
      calls += 1;
      return calls === 1 ? Promise.reject(new Error('net')) : realDownload(url, dest, signal);
    };
    const track = queuedTrack(asTrackId('t1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await jest.advanceTimersByTimeAsync(LONG_ADVANCE_MS);
    await drained;

    expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(SECOND_ATTEMPT);
    expect(track.entry?.status).toBe('ready');
  });

  it('retries a timed-out transfer and stops at three attempts', async () => {
    store.download = () => new Promise(() => {});
    const track = queuedTrack(asTrackId('t1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await jest.advanceTimersByTimeAsync(
      PIN_DOWNLOAD_TIMEOUT_MS * THIRD_ATTEMPT + PAST_LAST_ATTEMPT_MS,
    );
    await drained;

    expect(fetchAudioUrlsMock).toHaveBeenCalledTimes(THIRD_ATTEMPT);
    expect(track.entry?.status).toBe('failed');
  });

  it('does not retry when storage is full', async () => {
    store.freeBytes = MIN_FREE_BYTES - 1;
    const track = queuedTrack(asTrackId('t1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await jest.advanceTimersByTimeAsync(LONG_ADVANCE_MS);
    await drained;

    expect(fetchAudioUrlsMock).not.toHaveBeenCalled();
    expect(track.entry?.status).toBe('failed');
  });
});

interface SentEvent {
  type: string;
  payload?: Record<string, unknown>;
}
interface SentRequest {
  path: string;
  body: string;
}

describe('download_failed telemetry', () => {
  beforeEach(async () => {
    await signInTestUser();
    setPinnedFileStore(createMemoryFileStore());
    captureWarnings();
    jest.useFakeTimers();
    __http.reply(EVENTS_ROUTE, { status: 202 });
  });

  afterEach(() => {
    jest.useRealTimers();
    setPinnedFileStore();
    jest.restoreAllMocks();
  });

  function sentEvents(): SentEvent[] {
    return __http.requests
      .filter((request: SentRequest) => isEventPath(request.path))
      .map((request: SentRequest) => {
        const { type, payload } = parseJson<{ type: string; payload: Record<string, unknown> }>(
          request.body,
        );
        return { type, payload: { ...payload, session_id: undefined } };
      });
  }

  function eventsFor(trackId: string) {
    return sentEvents().filter(
      (e) => e.type === 'download_failed' && e.payload?.['track_id'] === trackId,
    );
  }

  it('sends one download_failed per failed attempt, retrying until the last, with no signed URL', async () => {
    const store = createMemoryFileStore();
    setPinnedFileStore(store);
    store.download = () => Promise.reject(new Error('net'));
    seededUrls['tel-1'] = { url: signedUrl('tel-1'), version: 'v1' };
    const track = queuedTrack(asTrackId('tel-1'));

    const drained = runDownloadQueue(
      track.set,
      track.get,
      port,
      noJitter,
      running,
      storage,
      testTelemetry,
    );
    await jest.advanceTimersByTimeAsync(DOWNLOAD_RETRY_BASE_MS * LONG_BACKOFF_FACTOR);
    await drained;

    expect(eventsFor('tel-1')).toEqual([
      { type: 'download_failed', payload: { track_id: 'tel-1', will_retry: true } },
      { type: 'download_failed', payload: { track_id: 'tel-1', will_retry: true } },
      { type: 'download_failed', payload: { track_id: 'tel-1', will_retry: false } },
    ]);
    expect(JSON.stringify(__http.requests)).not.toContain('sig=secret');
  });

  it('swallows a failed telemetry send so the download still fails cleanly', async () => {
    __http.reset();
    __http.fail(EVENTS_ROUTE);
    fetchAudioUrlsMock.mockRejectedValue(new ApiError(NOT_FOUND_STATUS, 'gone'));
    const track = queuedTrack(asTrackId('tel-2'));

    await runDownloadQueue(track.set, track.get, port, noJitter, running, storage, testTelemetry);
    await jest.advanceTimersByTimeAsync(DOWNLOAD_RETRY_BASE_MS);

    expect(track.entry?.status).toBe('failed');
    expect(eventsFor('tel-2')).toHaveLength(1);
  });
});
