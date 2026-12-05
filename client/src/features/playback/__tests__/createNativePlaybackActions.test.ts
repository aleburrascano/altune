import { testQueue as useQueueStore } from '@testing/fakes/playback/testQueue';
import { lastAddCall, trackPlayerMocks } from '@testing/fakes/trackPlayerDouble';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';
import { fieldOf } from '@testing/typedDoubles';

import {
  asTrackId,
  type TrackId,
  type TrackKey,
  trackKey,
  type PlaybackTrack,
} from '@shared/catalog';
import { createNativePlaybackActions as createNativePlaybackActionsOn } from '@features/playback/adapters/native/createNativePlaybackActions';
import { createTestPlaybackHttp, testApis } from '@testing/testApi';
import { swapUpcomingToLocal as swapUpcomingToLocalOn } from '@features/playback/adapters/native/nativeTrackSwap';
import {
  NativeQueueTimeoutError,
  type Fence,
} from '@features/playback/adapters/native/nativeQueueLock';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import {
  isIndexOutOfBounds,
  reportingQueueFailure as reportingQueueFailureOn,
  reportQueueFailure as reportQueueFailureOn,
} from '@features/playback/adapters/native/queueFailureReport';
import { libraryTrack, previewTrack } from '@features/playback/__tests__/fixtures';
import {
  createMemoryPlaybackPort,
  createTestSession,
  testStores,
} from '@features/playback/__tests__/fakes';
import type { NativePlaybackActions, SetDisplayedTrack } from '@features/playback/ports/ports';
import { signInTestUser } from '@testing/signInTestUser';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { resolveAfter } from '@testing/delays';
import { flushPromises } from '@testing/flushPromises';
const QUEUE_OUT_OF_SYNC_MESSAGE = 'The queue fell out of sync. Tap retry to reload it.';
const QUEUE_UPDATE_FAILED_MESSAGE = "Couldn't update the queue. Tap retry to resync.";
const QUEUE_OP_TIMEOUT_MS = 15_000;
const SECOND_TRACK = 2;
const PLAYED_TRACK = 3;
const RETRIED_TRACK = 7;
const REMEMBERED_TRACK = 9;
const APPENDED_TRACK = 10;
const FIRST_SEEK_MS = 1500;
const FIRST_SEEK_SECONDS = 1.5;
const LATER_SEEK_MS = 3000;
const ONE_SECOND_SEEK_MS = 1000;
const TWO_SECOND_SEEK_MS = 2000;
const TWO_SECOND_SEEK_SECONDS = 2;
const INDEX_PAST_NATIVE_WINDOW = 500;
const HEADERS_MS = 400;
const PRESIGN_MS = 900;
const AUDIO_URLS_DEADLINE_MS = 2500;
const SETTLE_MS = 30_000;

const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));
const { __http } = require('@testing/doubles/fetch.js');

function numberedPreviewTrack(n: number): PlaybackTrack {
  return previewTrack({
    source: { kind: 'preview', previewUrl: `https://cdn.example/${n}.mp3` },
    title: `Track ${n}`,
  });
}

let session: NativeSession;

beforeEach(() => {
  session = createTestSession();
  useQueueStore.getState().clearQueue();
  testStores().error.getState().clear();
});

function createNativePlaybackActions(
  queue: typeof useQueueStore,
  setTrack: SetDisplayedTrack,
  initialIsPlaying?: boolean,
): NativePlaybackActions {
  return createNativePlaybackActionsOn(session, queue, setTrack, initialIsPlaying);
}

function swapUpcomingToLocal(track: PlaybackTrack, uri: string) {
  return swapUpcomingToLocalOn(session, track, uri);
}

function wasSwappedToLocal(trackId: TrackId): boolean {
  return session.swaps.has(trackId);
}

function withNativeQueue<T>(op: (fence: Fence) => Promise<T>): Promise<T> {
  return session.queueLock.run(op);
}

function reportQueueFailure(key: TrackKey | null, op: string, err: unknown): void {
  reportQueueFailureOn(testStores(), key, op, err);
}

function reportingQueueFailure(
  getKey: () => TrackKey | null,
  op: string,
  run: () => Promise<unknown>,
): Promise<void> {
  return reportingQueueFailureOn(testStores(), getKey, op, run);
}

describe('createNativePlaybackActions', () => {
  it('play shows the track, clears the queue, and loads it natively', async () => {
    const setTrack = jest.fn();
    const { controls } = createNativePlaybackActions(useQueueStore, setTrack);
    useQueueStore
      .getState()
      .loadQueue([numberedPreviewTrack(1), numberedPreviewTrack(SECOND_TRACK)], 0, null);

    await controls.play(numberedPreviewTrack(PLAYED_TRACK));

    expect(setTrack).toHaveBeenCalledWith(numberedPreviewTrack(PLAYED_TRACK));
    expect(useQueueStore.getState().currentTrack()).toBeNull();
    expect(__player.calls('add')).toHaveLength(1);
    expect(__player.calls('play')).toHaveLength(1);
  });

  it('play reports a native load failure against the track', async () => {
    const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
    __player.failNext('add', new Error('native add failed'));

    await controls.play(numberedPreviewTrack(1));

    expect(testStores().error.getState()).toMatchObject({
      key: trackKey(numberedPreviewTrack(1)),
      kind: 'unknown',
      message: 'native add failed',
    });
  });

  it('play reports a refused stream load with the auth kind', async () => {
    const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
    __player.failNext(
      'add',
      Object.assign(new Error('Response code: 403'), { code: 'android-io-bad-http-status' }),
    );

    await controls.play(numberedPreviewTrack(1));

    expect(testStores().error.getState().kind).toBe('auth');
  });

  it('seekTo resumes playback only when it was last synced as playing', async () => {
    const native = createNativePlaybackActions(useQueueStore, jest.fn());

    native.controls.seekTo(FIRST_SEEK_MS);
    await flushPromises();
    expect(__player.calls('seekTo')).toEqual([[FIRST_SEEK_SECONDS]]);
    expect(__player.calls('play')).toHaveLength(0);

    native.syncIsPlaying(true);
    native.controls.seekTo(LATER_SEEK_MS);
    await flushPromises();
    expect(__player.calls('play')).toHaveLength(1);
  });

  it('seekTo honours the initial playing state before the first sync', async () => {
    const native = createNativePlaybackActions(useQueueStore, jest.fn(), true);

    native.controls.seekTo(TWO_SECOND_SEEK_MS);
    await flushPromises();

    expect(__player.calls('play')).toHaveLength(1);
  });

  it('retry replays the remembered track when no queue is active', async () => {
    const native = createNativePlaybackActions(useQueueStore, jest.fn());
    native.rememberTrack(numberedPreviewTrack(RETRIED_TRACK));

    native.controls.retry();
    await flushPromises();

    expect(__player.calls('add')[0]?.[0]).toMatchObject({ title: 'Track 7' });
  });

  describe('queue mutation failures', () => {
    let logged: RecordedLogs;

    beforeEach(() => {
      logged = recordLogs();
    });

    it('skip commands never reject to the UI handler', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      __player.failNext('skipToNext');

      await expect(controls.skipNext()).resolves.toBeUndefined();
    });

    function classifiedAs(err: unknown): unknown {
      logged = recordLogs();
      reportQueueFailure(null, 'probe', err);
      return fieldOf(logged.warnings[0]?.[1], 'kind');
    }

    function nativeError(code: string, message: string): Error {
      return Object.assign(new Error(message), { code });
    }

    it('reports a rejected skip against the current queue track instead of swallowing it', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      useQueueStore
        .getState()
        .loadQueue([numberedPreviewTrack(1), numberedPreviewTrack(SECOND_TRACK)], 0, null);
      __player.failNext('skipToNext', new Error('bridge hiccup'));

      await controls.skipNext();

      expect(testStores().error.getState()).toMatchObject({
        key: trackKey(numberedPreviewTrack(1)),
        kind: 'queue_update_failed',
        message: QUEUE_UPDATE_FAILED_MESSAGE,
      });
      expect(logged.warnings).toContainEqual([
        '[playback] native queue mutation failed',
        expect.objectContaining({ op: 'skipNext', kind: 'transient' }),
      ]);
    });

    it('skipPrevious classifies a stale-index rejection as permanent queue drift', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      useQueueStore.getState().loadQueue([numberedPreviewTrack(1)], 0, null);
      __player.failNext(
        'skipToPrevious',
        nativeError('index_out_of_bounds', 'The index is out of bounds'),
      );

      await expect(controls.skipPrevious()).resolves.toBeUndefined();

      expect(testStores().error.getState()).toMatchObject({
        key: trackKey(numberedPreviewTrack(1)),
        kind: 'queue_out_of_sync',
        message: QUEUE_OUT_OF_SYNC_MESSAGE,
      });
      expect(logged.warnings).toContainEqual([
        '[playback] native queue mutation failed',
        expect.objectContaining({
          op: 'skipPrevious',
          kind: 'permanent',
          code: 'index_out_of_bounds',
        }),
      ]);
    });

    it('removeQueueIndex reports nothing when the position is past the native window', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      useQueueStore.getState().loadQueue([numberedPreviewTrack(1)], 0, null);
      __player.failNext('remove', nativeError('index_out_of_bounds', 'The index is out of bounds'));

      await controls.removeQueueIndex(INDEX_PAST_NATIVE_WINDOW);

      expect(testStores().error.getState().key).toBeNull();
    });

    it('skipToQueueIndex rebuilds the native queue at a target past the native window', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      useQueueStore
        .getState()
        .loadQueue([numberedPreviewTrack(1), numberedPreviewTrack(SECOND_TRACK)], 0, null);
      __player.failNext('skip', nativeError('index_out_of_bounds', 'The index is out of bounds'));

      await controls.skipToQueueIndex(1);

      expect(testStores().error.getState().key).toBeNull();
      expect(__player.calls('add')[0]?.[0]).toMatchObject([
        { title: 'Track 1' },
        { title: 'Track 2' },
      ]);
    });

    it('skipToQueueIndex reports a skip timeout without rebuilding the native queue', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      useQueueStore
        .getState()
        .loadQueue([numberedPreviewTrack(1), numberedPreviewTrack(SECOND_TRACK)], 0, null);
      __player.failNext('skip', new NativeQueueTimeoutError(QUEUE_OP_TIMEOUT_MS));

      await controls.skipToQueueIndex(1);

      expect(testStores().error.getState()).toMatchObject({
        key: trackKey(numberedPreviewTrack(1)),
        kind: 'queue_update_failed',
      });
      expect(__player.calls('add')).toHaveLength(0);
    });

    it('reports a failed append against the remembered track when no queue is active', async () => {
      const native = createNativePlaybackActions(useQueueStore, jest.fn());
      native.rememberTrack(numberedPreviewTrack(REMEMBERED_TRACK));
      __player.failNext('add', nativeError('player_not_initialized', 'not initialized'));

      await native.controls.appendToQueue(numberedPreviewTrack(APPENDED_TRACK));

      expect(testStores().error.getState()).toMatchObject({
        key: trackKey(numberedPreviewTrack(REMEMBERED_TRACK)),
        kind: 'queue_out_of_sync',
        message: QUEUE_OUT_OF_SYNC_MESSAGE,
      });
    });

    it('classifies a native queue timeout as transient', () => {
      expect(classifiedAs(new NativeQueueTimeoutError(QUEUE_OP_TIMEOUT_MS))).toBe('transient');
      expect(classifiedAs(nativeError('no_current_item', 'none'))).toBe('permanent');
      expect(classifiedAs('not an error')).toBe('transient');
    });

    it('does not pin a stale failure on a track loaded after the op was issued', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      useQueueStore.getState().loadQueue([numberedPreviewTrack(1)], 0, null);
      __player.failNext('skipToNext');

      const pending = controls.skipNext();
      useQueueStore.getState().loadQueue([numberedPreviewTrack(SECOND_TRACK)], 0, null);
      await pending;

      expect(testStores().error.getState().key).toBeNull();
      expect(logged.warnings).toHaveLength(1);
    });

    it('logs but reports nothing when no track is displayed', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      __player.failNext('skipToNext');

      await controls.skipNext();

      expect(testStores().error.getState().key).toBeNull();
      expect(logged.warnings).toHaveLength(1);
    });
  });

  describe('transport commands', () => {
    let logged: RecordedLogs;

    beforeEach(() => {
      logged = recordLogs();
    });

    it('logs a rejected pause rather than leaving the rejection unhandled', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      __player.failNext('pause', new Error('no current item'));

      controls.pause();
      await flushPromises();

      expect(logged.warnings).toContainEqual([
        '[playback] native command failed',
        expect.objectContaining({ message: 'no current item' }),
      ]);
    });

    it('logs a rejected resume rather than leaving the rejection unhandled', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      __player.failNext('play', new Error('player not ready'));

      controls.resume();
      await flushPromises();

      expect(logged.warnings).toContainEqual([
        '[playback] native command failed',
        expect.objectContaining({ message: 'player not ready' }),
      ]);
    });

    it('reports a rejected seek against the current queue track', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      useQueueStore.getState().loadQueue([numberedPreviewTrack(1)], 0, null);
      __player.failNext(
        'seekTo',
        Object.assign(new Error('no current item'), { code: 'no_current_item' }),
      );

      controls.seekTo(FIRST_SEEK_MS);
      await flushPromises();

      expect(testStores().error.getState()).toMatchObject({
        key: trackKey(numberedPreviewTrack(1)),
        kind: 'queue_out_of_sync',
        message: QUEUE_OUT_OF_SYNC_MESSAGE,
      });
      expect(logged.warnings).toContainEqual([
        '[playback] native queue mutation failed',
        expect.objectContaining({ op: 'seekTo', kind: 'permanent' }),
      ]);
    });

    it('leaves the player paused when a pause lands during a seek in flight', async () => {
      const native = createNativePlaybackActions(useQueueStore, jest.fn(), true);
      let releaseSeek!: () => void;
      trackPlayerMocks.seekTo.mockImplementationOnce(
        () =>
          new Promise<void>((resolve) => {
            releaseSeek = resolve;
          }),
      );

      native.controls.seekTo(ONE_SECOND_SEEK_MS);
      await flushPromises();
      native.controls.pause();
      releaseSeek();
      await flushPromises();

      const play = trackPlayerMocks.play.mock.invocationCallOrder;
      const pause = trackPlayerMocks.pause.mock.invocationCallOrder;
      expect(pause).toHaveLength(1);
      expect(Math.max(...play, 0)).toBeLessThan(pause[0] ?? 0);
    });

    it('holds a resume until a seek in flight has settled natively', async () => {
      const native = createNativePlaybackActions(useQueueStore, jest.fn());
      let releaseSeek!: () => void;
      trackPlayerMocks.seekTo.mockImplementationOnce(
        () =>
          new Promise<void>((resolve) => {
            releaseSeek = resolve;
          }),
      );

      native.controls.seekTo(ONE_SECOND_SEEK_MS);
      await flushPromises();
      native.controls.resume();
      await flushPromises();

      expect(__player.calls('play')).toEqual([]);

      releaseSeek();
      await flushPromises();

      expect(__player.calls('play')).toHaveLength(1);
    });

    it('holds a second seek until the first has settled natively', async () => {
      const native = createNativePlaybackActions(useQueueStore, jest.fn());
      let releaseFirstSeek!: () => void;
      trackPlayerMocks.seekTo.mockImplementationOnce(
        () =>
          new Promise<void>((resolve) => {
            releaseFirstSeek = resolve;
          }),
      );

      native.controls.seekTo(ONE_SECOND_SEEK_MS);
      native.controls.seekTo(TWO_SECOND_SEEK_MS);
      await flushPromises();

      expect(__player.calls('seekTo')).toEqual([[1]]);

      releaseFirstSeek();
      await flushPromises();

      expect(__player.calls('seekTo')).toEqual([[1], [TWO_SECOND_SEEK_SECONDS]]);
    });
  });

  describe('stop', () => {
    it('resets the player and clears the displayed track', async () => {
      const setTrack = jest.fn();
      const { controls } = createNativePlaybackActions(useQueueStore, setTrack);

      controls.stop();
      await flushPromises();

      expect(__player.calls('reset')).toHaveLength(1);
      expect(setTrack).toHaveBeenCalledWith(null);
    });

    it('forgets tracks swapped to local so the bookkeeping matches the emptied player', async () => {
      const track = previewTrack({ source: { kind: 'library', trackId: asTrackId('trk-1') } });
      trackPlayerMocks.getQueue.mockResolvedValueOnce([{ id: trackKey(track) }]);
      await swapUpcomingToLocal(track, 'file:///cache/trk-1.mp3');
      expect(wasSwappedToLocal(asTrackId('trk-1'))).toBe(true);
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());

      controls.stop();
      await flushPromises();

      expect(wasSwappedToLocal(asTrackId('trk-1'))).toBe(false);
    });

    it('leaves the native queue empty when a queue load is still mid-flight', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());

      const loading = controls.startQueue(
        [numberedPreviewTrack(1), numberedPreviewTrack(SECOND_TRACK)],
        0,
      );
      controls.stop();
      await loading;
      await flushPromises();

      expect(__player.calls('add')).toHaveLength(0);
      expect(__player.calls('play')).toHaveLength(0);
      expect(__player.calls('reset')).toHaveLength(1);
    });

    it('waits for an in-flight native queue op instead of resetting underneath it', async () => {
      const { controls } = createNativePlaybackActions(useQueueStore, jest.fn());
      let releaseHeldOp!: () => void;
      const heldOp = withNativeQueue(
        () =>
          new Promise<void>((resolve) => {
            releaseHeldOp = resolve;
          }),
      );

      controls.stop();
      await flushPromises();
      expect(__player.calls('reset')).toHaveLength(0);

      releaseHeldOp();
      await heldOp;
      await flushPromises();

      expect(__player.calls('reset')).toHaveLength(1);
    });
  });
});

describe('reportingQueueFailure — the still-current policy lives once', () => {
  beforeEach(() => {
    recordLogs();
  });

  it('reports the rejection against the key its getter returns at rejection time', async () => {
    const key = trackKey(numberedPreviewTrack(1));

    await reportingQueueFailure(
      () => key,
      'probe',
      () => Promise.reject(new Error('boom')),
    );

    expect(testStores().error.getState().key).toBe(key);
  });

  it('reports nothing when the getter key changed between the call and the rejection', async () => {
    let key: TrackKey | null = trackKey(numberedPreviewTrack(1));

    await reportingQueueFailure(
      () => key,
      'probe',
      () => {
        key = trackKey(numberedPreviewTrack(SECOND_TRACK));
        return Promise.reject(new Error('boom'));
      },
    );

    expect(testStores().error.getState().key).toBeNull();
  });
});

describe('isIndexOutOfBounds', () => {
  it('is true only for the index_out_of_bounds native code', () => {
    expect(isIndexOutOfBounds({ code: 'index_out_of_bounds' })).toBe(true);
    expect(isIndexOutOfBounds({ code: 'no_current_item' })).toBe(false);
    expect(isIndexOutOfBounds(new Error('index_out_of_bounds'))).toBe(false);
    expect(isIndexOutOfBounds(null)).toBe(false);
  });
});

const nativePlay = trackPlayerMocks.play;

function installSlowMemoryPort(): void {
  const port = createMemoryPlaybackPort({
    audioUrls: { 'trk-1': { url: 'https://cdn.example/trk-1.mp3', version: 'v1' } },
  });
  session = createTestSession({
    ...port,
    audioRequestHeaders: () => resolveAfter(HEADERS_MS, {}),
    fetchAudioUrls: async (ids) => resolveAfter(PRESIGN_MS, await port.fetchAudioUrls(ids)),
  });
}

async function msUntilNativePlay(start: () => Promise<void>): Promise<number> {
  let playedAt: number | null = null;
  nativePlay.mockImplementationOnce(async () => {
    playedAt = Date.now();
  });
  const startedAt = Date.now();
  const done = start();
  await jest.advanceTimersByTimeAsync(SETTLE_MS);
  await done;
  if (playedAt === null) throw new Error('TrackPlayer.play was never called');
  return playedAt - startedAt;
}

function playThroughControls(track: PlaybackTrack): () => Promise<void> {
  const { controls } = createNativePlaybackActions(useQueueStore, () => undefined);
  return () => controls.play(track);
}

describe('time from tapping play to TrackPlayer.play, with simulated network latency', () => {
  beforeEach(async () => {
    await signInTestUser();
    useQueueStore.getState().clearQueue();
    await session.ensureSetup();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('a preview track starts with no network wait', async () => {
    installSlowMemoryPort();

    expect(await msUntilNativePlay(playThroughControls(previewTrack()))).toBe(0);
  });

  it('a library track waits only for the slower of headers and presign, because they run in parallel', async () => {
    installSlowMemoryPort();

    const elapsed = await msUntilNativePlay(playThroughControls(libraryTrack()));

    expect(elapsed).toBe(Math.max(HEADERS_MS, PRESIGN_MS));
  });

  it('a stalled presign on a weak signal holds play only until the audio-urls deadline, then streams', async () => {
    session = createTestSession(createTestPlaybackHttp({ pinnedUri: () => undefined }));
    __http.hang('POST /v1/audio-urls');
    const track = libraryTrack({ source: { kind: 'library', trackId: asTrackId('trk-1') } });

    const elapsed = await msUntilNativePlay(playThroughControls(track));

    expect(elapsed).toBe(AUDIO_URLS_DEADLINE_MS);
    expect(lastAddCall()[0]?.url).toBe(testApis.audio.audioStreamUrl(asTrackId('trk-1')));
  });
});
