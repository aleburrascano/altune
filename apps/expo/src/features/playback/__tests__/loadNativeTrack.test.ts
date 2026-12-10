import { testQueue as useQueueStore } from '@testing/fakes/playback/testQueue';
import TrackPlayer, { Event } from 'react-native-track-player';
import type { WireSchemas } from '@shared/wire';
import {
  addCalls,
  addedTracks,
  lastAddCall,
  trackPlayerDouble,
  trackPlayerMocks,
} from '@testing/fakes/trackPlayerDouble';
import { mockOf, parseJson } from '@testing/typedDoubles';
import { asTrackId, trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks } from '@features/playback/core/queueTypes';
import { ApiError, HTTP_UNAUTHORIZED } from '@shared/failure';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { networkOff } from '@testing/networkOff';
import type { PlaybackPort } from '@features/playback/ports/ports';
import {
  appendNativeTrack as appendNativeTrackOn,
  insertNativeTrackNext as insertNativeTrackNextOn,
  loadNativeQueue as loadNativeQueueOn,
  loadNativeTrack as loadNativeTrackOn,
  reconcileAfterQueueTimeouts,
  refreshUpcomingPresign as refreshUpcomingPresignOn,
  type LoadNativeTrackOptions,
} from '@features/playback/adapters/native/loadNativeTrack';
import { reorderUpcomingNative as reorderUpcomingNativeOn } from '@features/playback/adapters/native/rebuildNativeTail';
import type { Fence } from '@features/playback/adapters/native/nativeQueueLock';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { toNativeTrack } from '@features/playback/adapters/native/nativeTrack';
import { NATIVE_QUEUE_WINDOW } from '@features/playback/core/presignWindow';
import { createPlayerStores } from '@features/playback/core/playerStores';
import { resetPlaybackForSignOut as resetPlaybackForSignOutOn } from '@features/playback/adapters/native/playbackService';
import {
  createTestPlaybackService,
  createTestSession,
  createMemoryPlaybackPort,
  type MemoryPlaybackSeed,
  testStores,
} from '@features/playback/__tests__/fakes';
import { createTestPlaybackHttp } from '@testing/testApi';
import { testTelemetry } from '@testing/testServices';
import {
  libraryTrack,
  previewTrack,
  libraryTrackWithId,
  libraryTrackList,
  previewTrackList,
  cdnAudioUrls,
} from '@features/playback/__tests__/fixtures';
import { signInTestUser } from '@testing/signInTestUser';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';

const { pinnedStore } = testOffline;

const NATIVE_QUEUE_OP_TIMEOUT_MS = 15_000;
const FORBIDDEN_STATUS = 403;
const STREAM_AUDIO_URL_PATTERN = /\/v1\/tracks\/t1\/audio$/;
const THIRD_ROW = 2;
const FOURTH_ROW = 3;
const THREE_TRACKS = 3;
const FIVE_TRACKS = 5;
const START_POSITION_MS = 5000;
const LOAD_AND_APPEND_ADDS = 2;
const LONG_QUEUE_LENGTH = 60;
const ADVANCED_INDEX = 20;
const EARLY_INDEX = 5;
const RESTORED_ACTIVE_INDEX = 300;
const PAST_END_INDEX = 7;
const FLUSH_TURNS = 10;
const LEADING_AND_TRAILING_REBUILDS = 2;
const SIX_MORE_DEADLINES_AND_ONE = 7;
const CONCURRENT_HUNG_OPS = 3;
const MANY_DEADLINES = 8;
const FEW_DEADLINES = 3;

interface NativeTrackRef {
  id: string;
}

interface ActiveTrackChange {
  index: number;
  track: NativeTrackRef;
}

const FIRST_TRACK_BUILD_LOADS_IMAGE_AND_ARTWORK_TIMEOUT_MS = 30_000;

function loadImageAndArtworkBeforeAnyTestStartsItsClock(): void {
  const warmup = createTestSession(
    createTestPlaybackHttp({ pinnedUri: testOffline.resolvePinnedUri }),
    createPlayerStores(testTelemetry),
  );
  toNativeTrack(warmup, previewTrack());
}

let session: NativeSession;
let stopReconciling: (() => void) | null = null;

function startSessionOver(port: PlaybackPort): PlaybackPort {
  stopReconciling?.();
  session = createTestSession(port);
  stopReconciling = reconcileAfterQueueTimeouts(session, useQueueStore);
  return port;
}

function refreshUpcomingPresign(currentIndex: number): Promise<void> {
  return refreshUpcomingPresignOn(session, useQueueStore, currentIndex);
}

function reorderUpcomingNative(upcoming: readonly PlaybackTrack[]): Promise<void> {
  return reorderUpcomingNativeOn(session, useQueueStore, upcoming);
}

function loadNativeTrack(track: PlaybackTrack, options?: LoadNativeTrackOptions): Promise<void> {
  return loadNativeTrackOn(session, track, options);
}

function loadNativeQueue(
  tracks: readonly PlaybackTrack[],
  startIndex: number,
  options?: LoadNativeTrackOptions,
): Promise<void> {
  return loadNativeQueueOn(session, tracks, startIndex, options);
}

function appendNativeTrack(queue: typeof useQueueStore, track: PlaybackTrack): Promise<void> {
  return appendNativeTrackOn(session, queue, track);
}

function insertNativeTrackNext(
  queue: typeof useQueueStore,
  track: PlaybackTrack,
  position: number,
): Promise<void> {
  return insertNativeTrackNextOn(session, queue, track, position);
}

function claimLoad(): void {
  session.loadTokens.claim();
}

function markPresignedFrom(startIndex: number, available: number): void {
  session.presignWindow.markPresignedFrom(startIndex, available);
}

function withNativeQueue<T>(op: (fence: Fence) => Promise<T>): Promise<T> {
  return session.queueLock.run(op);
}

function forgetAllSwaps(): void {
  session.swaps.clear();
}

function resetPlaybackForSignOut(queue: typeof useQueueStore): Promise<void> {
  return resetPlaybackForSignOutOn(session, queue);
}

function playbackService(): Promise<void> {
  return createTestPlaybackService(session)();
}

beforeAll(() => {
  loadImageAndArtworkBeforeAnyTestStartsItsClock();
}, FIRST_TRACK_BUILD_LOADS_IMAGE_AND_ARTWORK_TIMEOUT_MS);

const __player = trackPlayerDouble;
const { __http } = require('@testing/doubles/fetch.js');

function installMemoryPort(
  seed: MemoryPlaybackSeed = {},
  override: Partial<PlaybackPort> = {},
): PlaybackPort {
  return startSessionOver({
    ...createMemoryPlaybackPort(seed),
    pinnedUri: testOffline.resolvePinnedUri,
    ...override,
  });
}

function holdFirstUrlFetch(): () => void {
  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  let held = false;
  installMemoryPort(
    {},
    {
      fetchAudioUrls: async () => {
        if (!held) {
          held = true;
          await gate;
        }
        return [];
      },
    },
  );
  return release;
}

const nativePlayer = trackPlayerMocks;
const STUBBED_PLAYER_METHODS = [
  'add',
  'getActiveTrack',
  'getActiveTrackIndex',
  'getQueue',
  'load',
  'remove',
  'removeUpcomingTracks',
  'reset',
  'seekTo',
  'skip',
] as const;
const defaultPlayerImpls = new Map(
  STUBBED_PLAYER_METHODS.map((name) => [name, nativePlayer[name].getMockImplementation()]),
);

function restorePlayerDefault(name: (typeof STUBBED_PLAYER_METHODS)[number]): void {
  nativePlayer[name].mockReset().mockImplementation(defaultPlayerImpls.get(name));
}

beforeEach(async () => {
  await signInTestUser();
  for (const name of STUBBED_PLAYER_METHODS) restorePlayerDefault(name);
  startSessionOver(createTestPlaybackHttp({ pinnedUri: testOffline.resolvePinnedUri }));
  useQueueStore.getState().clearQueue();
});

afterEach(() => {
  stopReconciling?.();
  stopReconciling = null;
});

describe('loadNativeQueue rollback of a failed add', () => {
  function lastCallOrder(fn: unknown): number {
    const order = mockOf(fn).mock.invocationCallOrder;
    return order[order.length - 1] ?? -1;
  }

  describe('loadNativeQueue — failed multi-track add rolls back the native queue', () => {
    it('resets the native queue after the add throws, then rethrows the add error', async () => {
      const addError = new Error('bridge dropped after 3 of 5 tracks');
      __player.failNext('add', addError);

      await expect(
        loadNativeQueue(previewTrackList(FIVE_TRACKS), THIRD_ROW, { autoplay: false }),
      ).rejects.toBe(addError);

      expect(__player.calls('add')).toHaveLength(1);
      expect(lastCallOrder(TrackPlayer.reset)).toBeGreaterThan(lastCallOrder(TrackPlayer.add));
      expect(__player.calls('skip')).toHaveLength(0);
      expect(__player.calls('play')).toHaveLength(0);
    });

    it('surfaces the add error even when the rollback reset also fails', async () => {
      const addError = new Error('add failed');
      trackPlayerMocks.add.mockImplementationOnce(async () => {
        __player.failNext('reset', new Error('reset failed'));
        throw addError;
      });

      await expect(
        loadNativeQueue(previewTrackList(THREE_TRACKS), 0, { autoplay: false }),
      ).rejects.toBe(addError);
      expect(lastCallOrder(TrackPlayer.reset)).toBeGreaterThan(lastCallOrder(TrackPlayer.add));
    });

    it('skips the rollback when a newer load superseded it before the add rejected', async () => {
      const addError = new Error('late add rejection');
      trackPlayerMocks.add.mockImplementationOnce(async () => {
        claimLoad();
        throw addError;
      });

      await expect(
        loadNativeQueue(previewTrackList(THREE_TRACKS), 0, { autoplay: false }),
      ).rejects.toBe(addError);
      expect(lastCallOrder(TrackPlayer.reset)).toBeLessThan(lastCallOrder(TrackPlayer.add));
    });

    it('does not reset again when the add succeeds', async () => {
      await loadNativeQueue(previewTrackList(THREE_TRACKS), 1, { autoplay: false });

      expect(__player.calls('reset')).toHaveLength(1);
      expect(lastCallOrder(TrackPlayer.skip)).toBeGreaterThan(lastCallOrder(TrackPlayer.add));
    });
  });
});

describe('native ops superseded by a newer load', () => {
  function supersedeDuring(fn: unknown): void {
    mockOf(fn).mockImplementationOnce(async () => {
      claimLoad();
    });
  }

  describe('a native op that outlived the lock deadline stops touching the player once a newer load claimed the token (#2527)', () => {
    it('queue load: no skip, seek or play after a newer load claimed the token during add', async () => {
      supersedeDuring(TrackPlayer.add);

      await loadNativeQueue(previewTrackList(THREE_TRACKS), THIRD_ROW, {
        startPositionMs: START_POSITION_MS,
      });

      expect(__player.calls('skip')).toHaveLength(0);
      expect(__player.calls('seekTo')).toHaveLength(0);
      expect(__player.calls('play')).toHaveLength(0);
    });

    it('queue load: no seek or play after a newer load claimed the token during skip', async () => {
      supersedeDuring(TrackPlayer.skip);

      await loadNativeQueue(previewTrackList(THREE_TRACKS), THIRD_ROW, {
        startPositionMs: START_POSITION_MS,
      });

      expect(__player.calls('seekTo')).toHaveLength(0);
      expect(__player.calls('play')).toHaveLength(0);
    });

    it('queue load: no play after a newer load claimed the token during seekTo', async () => {
      supersedeDuring(TrackPlayer.seekTo);

      await loadNativeQueue(previewTrackList(THREE_TRACKS), 0, {
        startPositionMs: START_POSITION_MS,
      });

      expect(__player.calls('play')).toHaveLength(0);
    });

    it('single-track load: no seek or play after a newer load claimed the token during add', async () => {
      supersedeDuring(TrackPlayer.add);

      await loadNativeTrack(previewTrackList(1)[0]!, { startPositionMs: START_POSITION_MS });

      expect(__player.calls('seekTo')).toHaveLength(0);
      expect(__player.calls('play')).toHaveLength(0);
    });

    it('tail rebuild: no add after a newer load claimed the token during the active-track lookup', async () => {
      const getActive = trackPlayerMocks.getActiveTrack;
      getActive.mockImplementationOnce(async () => undefined);
      supersedeDuring(getActive);

      await reorderUpcomingNative(previewTrackList(THREE_TRACKS));

      expect(__player.calls('removeUpcomingTracks')).toHaveLength(0);
      expect(__player.calls('add')).toHaveLength(0);
    });

    it('tail rebuild: no add after a newer load claimed the token during removeUpcomingTracks', async () => {
      supersedeDuring(TrackPlayer.removeUpcomingTracks);

      await reorderUpcomingNative(previewTrackList(THREE_TRACKS));

      expect(__player.calls('add')).toHaveLength(0);
    });
  });
});

describe('presign failure and pinned audio', () => {
  const PINNED_URI = 'file:///document/offline-audio/t1.mp3';
  const TRACK = libraryTrackWithId('t1');

  function pinnedVersion(trackId: string): string | undefined {
    const entry = pinnedStore.getState().entries[trackId];
    return entry?.status === 'ready' ? entry.version : undefined;
  }

  function addedUrls(): string[] {
    return addedTracks().map((t) => t.url);
  }

  beforeEach(() => {
    recordLogs();
    pinnedStore.setState({
      entries: {
        t1: { trackId: asTrackId('t1'), status: 'ready', uri: PINNED_URI, version: 'v1' },
      },
      queue: [],
      isWorking: false,
    });
  });

  describe('presign failure and pinned audio (#828)', () => {
    it.each([HTTP_UNAUTHORIZED, FORBIDDEN_STATUS])(
      'does not serve the pinned file when presign is denied with %i',
      async (status) => {
        __http.reply('POST /v1/audio-urls', { status, json: { code: 'forbidden' } });

        await loadNativeTrack(TRACK, { autoplay: false });

        expect(addedUrls()).toHaveLength(1);
        expect(addedUrls()).not.toContain(PINNED_URI);
        expect(addedUrls()[0]).toMatch(STREAM_AUDIO_URL_PATTERN);
      },
    );

    it('does not serve the pinned file to a queue load or append when denied', async () => {
      __http.reply('POST /v1/audio-urls', { status: 403 });

      await loadNativeQueue([TRACK], 0, { autoplay: false });
      await appendNativeTrack(useQueueStore, TRACK);

      expect(addedUrls()).toHaveLength(LOAD_AND_APPEND_ADDS);
      expect(addedUrls()).not.toContain(PINNED_URI);
    });

    it('still serves the pinned file when presign fails because the device is offline', async () => {
      __http.fail('POST /v1/audio-urls');

      await loadNativeTrack(TRACK, { autoplay: false });

      expect(addedUrls()).toEqual([PINNED_URI]);
    });

    it('[offline:play-pinned] plays a downloaded track from its file with every request failing', async () => {
      networkOff();

      await loadNativeQueue([TRACK], 0, { autoplay: false });

      expect(addedUrls()).toEqual([PINNED_URI]);
    });

    it('still serves the pinned file when the server faults rather than denies', async () => {
      __http.reply('POST /v1/audio-urls', { status: 503 });

      await loadNativeTrack(TRACK, { autoplay: false });

      expect(addedUrls()).toEqual([PINNED_URI]);
    });

    it('serves the pinned file when presign succeeds with a matching version', async () => {
      __http.reply('POST /v1/audio-urls', {
        json: { urls: [{ track_id: 't1', url: 'https://signed.example/t1', version: 'v1' }] },
      });

      await loadNativeTrack(TRACK, { autoplay: false });

      expect(addedUrls()).toEqual([PINNED_URI]);
    });

    it('streams instead of the pinned file, and drops the stale copy, when the server has moved on a version', async () => {
      __http.reply('POST /v1/audio-urls', {
        json: { urls: [{ track_id: 't1', url: 'https://signed.example/t1', version: 'v2' }] },
      });

      await loadNativeTrack(TRACK, { autoplay: false });

      expect(addedUrls()).toEqual(['https://signed.example/t1']);
      expect(pinnedVersion('t1')).not.toBe('v1');
    });
  });
});

describe('native queue ops superseded by a sign-out or queue switch', () => {
  const A_TRACK = libraryTrackWithId('trk-of-a');
  const B_TRACK = libraryTrackWithId('trk-of-b');

  function nativeAddedIds(): string[] {
    return addedTracks().map((t) => t.id);
  }

  describe('native queue ops in flight at sign-out (#827)', () => {
    it('an append started before sign-out does not add the track after the reset', async () => {
      const append = appendNativeTrack(useQueueStore, A_TRACK);
      await resetPlaybackForSignOut(useQueueStore);
      await append;

      expect(__player.calls('reset')).toHaveLength(1);
      expect(__player.calls('add')).toHaveLength(0);
    });

    it('an insert-next started before sign-out does not add the track after the reset', async () => {
      const insert = insertNativeTrackNext(useQueueStore, A_TRACK, 1);
      await resetPlaybackForSignOut(useQueueStore);
      await insert;

      expect(__player.calls('add')).toHaveLength(0);
    });

    it('an upcoming reorder started before sign-out leaves the reset queue alone', async () => {
      const reorder = reorderUpcomingNative([A_TRACK]);
      await resetPlaybackForSignOut(useQueueStore);
      await reorder;

      expect(__player.calls('removeUpcomingTracks')).toHaveLength(0);
      expect(__player.calls('add')).toHaveLength(0);
    });

    it('an append started after sign-out still reaches the native queue', async () => {
      await resetPlaybackForSignOut(useQueueStore);
      await appendNativeTrack(useQueueStore, A_TRACK);

      expect(__player.calls('add')).toHaveLength(1);
    });
  });

  describe('native queue ops in flight at a queue switch (#1731)', () => {
    function loadQueueB(): Promise<void> {
      return loadNativeQueue([B_TRACK], 0, { autoplay: false });
    }

    it('an append started against the old queue does not add its track to the new one', async () => {
      const append = appendNativeTrack(useQueueStore, A_TRACK);
      await loadQueueB();
      await append;

      expect(nativeAddedIds()).toEqual([trackKey(B_TRACK)]);
    });

    it('an insert-next started against the old queue does not add its track to the new one', async () => {
      const insert = insertNativeTrackNext(useQueueStore, A_TRACK, 1);
      await loadQueueB();
      await insert;

      expect(nativeAddedIds()).toEqual([trackKey(B_TRACK)]);
    });

    it('an upcoming reorder started against the old queue leaves the new one intact', async () => {
      const reorder = reorderUpcomingNative([A_TRACK]);
      await loadQueueB();
      await reorder;

      expect(__player.calls('removeUpcomingTracks')).toHaveLength(0);
      expect(nativeAddedIds()).toEqual([trackKey(B_TRACK)]);
    });

    it('an append started after the switch reaches the new queue', async () => {
      await loadQueueB();
      await appendNativeTrack(useQueueStore, A_TRACK);

      expect(nativeAddedIds()).toEqual([trackKey(B_TRACK), trackKey(A_TRACK)]);
    });
  });
});

describe('the presign window', () => {
  function presignedTrackIds(): Set<string> {
    const ids = new Set<string>();
    const requests: { path: string; body?: string }[] = __http.requests;
    for (const req of requests) {
      if (req.path !== '/v1/audio-urls' || typeof req.body !== 'string') continue;
      const parsed = parseJson<WireSchemas['ResolveAudioURLsRequest']>(req.body);
      const trackIds = parsed.track_ids;
      if (trackIds === undefined) continue;
      for (const id of trackIds) ids.add(id);
    }
    return ids;
  }

  function addedTrackKeys(): string[][] {
    return addCalls().map((call) => call.map((t) => t.id));
  }

  function loadedQueue(count: number, startIndex: number): Promise<void> {
    useQueueStore.getState().loadQueue(libraryTrackList(count), startIndex, null);
    return loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), startIndex, {
      autoplay: false,
    });
  }

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
    __http.reply('POST /v1/audio-urls', { json: { urls: [] } });
  });

  describe('refreshUpcomingPresign — presign window slides beyond the first 25 as the queue advances', () => {
    it('presigns only the first 25 tracks at queue start', async () => {
      const library = libraryTrackList(LONG_QUEUE_LENGTH);
      useQueueStore.getState().loadQueue(library, 0, null);

      await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, { autoplay: false });

      const presigned = presignedTrackIds();
      expect(presigned.has('t0')).toBe(true);
      expect(presigned.has('t24')).toBe(true);
      expect(presigned.has('t30')).toBe(false);
    });

    it('presigns a track beyond the first 25 once the queue advances near the window edge', async () => {
      const library = libraryTrackList(LONG_QUEUE_LENGTH);
      useQueueStore.getState().loadQueue(library, 0, null);
      await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, { autoplay: false });
      expect(presignedTrackIds().has('t30')).toBe(false);

      useQueueStore.getState().skipToIndex(ADVANCED_INDEX);
      await refreshUpcomingPresign(ADVANCED_INDEX);

      expect(presignedTrackIds().has('t30')).toBe(true);
    });

    it('does not re-presign while the active track is still deep inside the presigned window', async () => {
      const library = libraryTrackList(LONG_QUEUE_LENGTH);
      useQueueStore.getState().loadQueue(library, 0, null);
      await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, { autoplay: false });
      const requestsAfterLoad = __http.countFor('POST /v1/audio-urls');

      useQueueStore.getState().skipToIndex(EARLY_INDEX);
      await refreshUpcomingPresign(EARLY_INDEX);

      expect(__http.countFor('POST /v1/audio-urls')).toBe(requestsAfterLoad);
    });
  });

  const RESTORED_QUEUE_LENGTH = 2000;

  function appendedTrack(): PlaybackTrack {
    return libraryTrack({
      source: { kind: 'library', trackId: asTrackId('t-appended') },
      title: 'Appended',
    });
  }

  describe('the native queue window — a queue far larger than the presign window', () => {
    it('marshals one window at load, not the whole queue', async () => {
      await loadedQueue(RESTORED_QUEUE_LENGTH, 0);

      const [added] = addedTrackKeys();
      expect(added).toHaveLength(NATIVE_QUEUE_WINDOW + 1);
      expect(added?.at(-1)).toBe(`library:t${NATIVE_QUEUE_WINDOW}`);
    });

    it('keeps every position before the active track, so a native index is still a queue index', async () => {
      await loadedQueue(RESTORED_QUEUE_LENGTH, RESTORED_ACTIVE_INDEX);

      const [added] = addedTrackKeys();
      expect(added?.[300]).toBe('library:t300');
      expect(added).toHaveLength(RESTORED_ACTIVE_INDEX + 1 + NATIVE_QUEUE_WINDOW);
    });

    it('slides the window forward on a presign refresh instead of re-pushing the remaining queue', async () => {
      await loadedQueue(RESTORED_QUEUE_LENGTH, 0);
      const addsAtLoad = addedTrackKeys().length;

      useQueueStore.getState().skipToIndex(ADVANCED_INDEX);
      await refreshUpcomingPresign(ADVANCED_INDEX);

      const slid = addedTrackKeys()[addsAtLoad];
      expect(slid).toHaveLength(NATIVE_QUEUE_WINDOW);
      expect(slid?.[0]).toBe('library:t21');
      expect(slid?.at(-1)).toBe(`library:t${ADVANCED_INDEX + NATIVE_QUEUE_WINDOW}`);
    });

    it('leaves an append beyond the window edge to the next slide, so it cannot play early', async () => {
      await loadedQueue(RESTORED_QUEUE_LENGTH, 0);
      const addsAtLoad = addedTrackKeys().length;

      useQueueStore.getState().enqueue(appendedTrack());
      await appendNativeTrack(useQueueStore, appendedTrack());

      expect(addedTrackKeys()).toHaveLength(addsAtLoad);
    });

    it('appends to the native queue while the whole queue still fits inside the window', async () => {
      await loadedQueue(THREE_TRACKS, 0);

      useQueueStore.getState().enqueue(appendedTrack());
      await appendNativeTrack(useQueueStore, appendedTrack());

      expect(addedTrackKeys().at(-1)).toEqual(['library:t-appended']);
    });
  });

  const NATIVE_QUEUE_TIMEOUT_MESSAGE = 'Playback command timed out after 15s';

  function failNextReorder(): void {
    __player.failNext('add', new Error(NATIVE_QUEUE_TIMEOUT_MESSAGE));
  }

  function settled(): Promise<void> {
    return flushPromises();
  }

  describe('a presign slide whose native reorder rejects', () => {
    it('leaves the window unmarked, so the next active-track change slides it again', async () => {
      await loadedQueue(LONG_QUEUE_LENGTH, 0);
      useQueueStore.getState().skipToIndex(ADVANCED_INDEX);
      failNextReorder();
      await expect(refreshUpcomingPresign(ADVANCED_INDEX)).rejects.toThrow(
        NATIVE_QUEUE_TIMEOUT_MESSAGE,
      );

      const presignsAfterFailure = __http.countFor('POST /v1/audio-urls');
      await refreshUpcomingPresign(ADVANCED_INDEX);

      expect(__http.countFor('POST /v1/audio-urls')).toBe(presignsAfterFailure + 1);
      expect(addedTrackKeys().at(-1)?.[0]).toBe('library:t21');
    });

    it('marks the window only once a slide has installed the URLs', async () => {
      await loadedQueue(LONG_QUEUE_LENGTH, 0);
      useQueueStore.getState().skipToIndex(ADVANCED_INDEX);
      failNextReorder();
      await expect(refreshUpcomingPresign(ADVANCED_INDEX)).rejects.toThrow(
        NATIVE_QUEUE_TIMEOUT_MESSAGE,
      );
      await refreshUpcomingPresign(ADVANCED_INDEX);

      const presignsAfterRetry = __http.countFor('POST /v1/audio-urls');
      await refreshUpcomingPresign(ADVANCED_INDEX);

      expect(__http.countFor('POST /v1/audio-urls')).toBe(presignsAfterRetry);
    });
  });

  describe('the playback service reacting to a failed presign slide', () => {
    function onActiveTrackChanged(): (data: ActiveTrackChange) => void {
      const registration = __player
        .calls('addEventListener')
        .find(([event]) => event === Event.PlaybackActiveTrackChanged);
      const listener = registration?.[1];
      if (typeof listener !== 'function') {
        throw new Error('no PlaybackActiveTrackChanged listener was registered');
      }
      return (data) => {
        Reflect.apply(listener, undefined, [data]);
      };
    }

    afterEach(() => {
      testStores().error.getState().clear();
    });

    it('reports the failure against the playing track instead of dropping it', async () => {
      await loadedQueue(LONG_QUEUE_LENGTH, 0);
      await playbackService();
      failNextReorder();

      onActiveTrackChanged()({ index: 20, track: { id: 'library:t20' } });
      await settled();

      expect(testStores().error.getState()).toMatchObject({
        key: 'library:t20',
        kind: 'queue_update_failed',
      });
    });
  });
});

describe('presign failure trace', () => {
  const player = trackPlayerMocks;

  let logged: RecordedLogs;

  beforeEach(() => {
    forgetAllSwaps();
    useQueueStore.getState().clearQueue();
    installMemoryPort({ audioUrls: cdnAudioUrls(['t0', 't1']) });
    player.getQueue.mockResolvedValue([]);
    logged = recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  describe('failure traces — a presigned URL never reaches the log', () => {
    const SIGNED_URL =
      'https://audio.altune.example/tracks/t1.m4a?X-Amz-Signature=deadbeefcafe&token=s3cr3t-token';

    function everythingLogged(): string {
      return logged.text();
    }

    it('redacts a signed URL a presign rejection carries, keeping its classification', async () => {
      installMemoryPort(
        {},
        {
          fetchAudioUrls: () =>
            Promise.reject(new ApiError(FORBIDDEN_STATUS, `GET ${SIGNED_URL} denied`)),
        },
      );
      const tracks = [libraryTrackWithId('t0'), libraryTrackWithId('t1')];
      useQueueStore.getState().loadQueue(tracks, 0, null);

      await loadNativeQueue(tracks, 0, { autoplay: false });

      expect(logged.warnings).toContainEqual([
        '[playback] presign failed',
        {
          trackIds: ['t0', 't1'],
          error: { kind: 'auth', message: 'GET [redacted url] denied' },
        },
      ]);
      expect(everythingLogged()).not.toContain('s3cr3t-token');
    });
  });

  describe('loadNativeQueue — presign failure trace', () => {
    it('logs the track ids it could not presign and still loads the queue', async () => {
      const boom = new Error('presign 503');
      installMemoryPort({}, { fetchAudioUrls: () => Promise.reject(boom) });
      const tracks = [libraryTrackWithId('t0'), libraryTrackWithId('t1')];
      useQueueStore.getState().loadQueue(tracks, 0, null);

      await loadNativeQueue(tracks, 0, { autoplay: false });

      expect(logged.warnings).toContainEqual([
        '[playback] presign failed',
        {
          trackIds: ['t0', 't1'],
          error: { kind: 'unknown', message: 'presign 503' },
        },
      ]);
      expect(player.add).toHaveBeenCalledTimes(1);
      expect(player.add).toHaveBeenCalledWith([
        expect.objectContaining({ id: trackKey(tracks[0]!) }),
        expect.objectContaining({ id: trackKey(tracks[1]!) }),
      ]);
    });
  });
});

describe('insertNativeTrackNext', () => {
  beforeEach(() => {
    installMemoryPort();
  });

  const player = trackPlayerMocks;

  const A = libraryTrackWithId('a');
  const B = libraryTrackWithId('b');
  const C = libraryTrackWithId('c');

  afterEach(() => {
    restorePlayerDefault('add');
    restorePlayerDefault('getQueue');
    useQueueStore.getState().clearQueue();
  });

  describe('insertNativeTrackNext with a duplicate of the next track (#2703)', () => {
    it('adds the duplicate when native does not yet hold it', async () => {
      useQueueStore.getState().loadQueue([A, B, C], 0, null);
      let native: { id: string }[] = [A, B, C].map((t) => ({ id: trackKey(t) }));
      player.getQueue!.mockImplementation(async () => native);
      player.add!.mockImplementation(async (added: NativeTrackRef, at: number) => {
        native = [...native.slice(0, at), added, ...native.slice(at)];
      });

      useQueueStore.getState().playNext(B);
      await insertNativeTrackNext(useQueueStore, B, 1);

      expect(native.map((n) => n.id)).toEqual([A, B, B, C].map(trackKey));
    });
  });
});

describe('reorderUpcomingNative against native auto-advance and reorder bursts', () => {
  beforeEach(() => {
    installMemoryPort();
  });

  interface NativeItem {
    id: string;
  }
  const player = trackPlayerMocks;

  let nativeQueue: NativeItem[];
  let nativeIndex: number;
  let tailRebuilds: number;

  function modelNativePlayer(items: readonly PlaybackTrack[], active: number): void {
    nativeQueue = items.map((t) => ({ id: trackKey(t) }));
    nativeIndex = active;
    tailRebuilds = 0;
    player.add!.mockImplementation(async (added: NativeItem | NativeItem[]) => {
      nativeQueue = [...nativeQueue, ...(Array.isArray(added) ? added : [added])];
    });
    player.removeUpcomingTracks!.mockImplementation(async () => {
      tailRebuilds += 1;
      nativeQueue = nativeQueue.slice(0, nativeIndex + 1);
    });
    player.getActiveTrack!.mockImplementation(async () => nativeQueue[nativeIndex]);
    player.getActiveTrackIndex!.mockImplementation(async () => nativeIndex);
  }

  function nativeAutoAdvance(): void {
    nativeIndex += 1;
    const active = nativeQueue[nativeIndex]!;
    useQueueStore.getState().syncCurrentIndex(nativeIndex, active.id);
  }

  const deferredUrls = holdFirstUrlFetch;

  async function flush(): Promise<void> {
    for (let i = 0; i < FLUSH_TURNS; i++) await Promise.resolve();
  }

  const A = libraryTrackWithId('a');
  const B = libraryTrackWithId('b');
  const C = libraryTrackWithId('c');
  const D = libraryTrackWithId('d');

  afterEach(() => {
    for (const name of [
      'add',
      'removeUpcomingTracks',
      'getActiveTrack',
      'getActiveTrackIndex',
    ] as const) {
      restorePlayerDefault(name);
    }
    useQueueStore.getState().clearQueue();
  });

  describe('reorderUpcomingNative racing a native auto-advance (#816)', () => {
    it('does not duplicate the track native advanced to while URLs were resolving', async () => {
      useQueueStore.getState().loadQueue([A, B, C, D], 0, null);
      useQueueStore.getState().reorderQueue(THIRD_ROW, 1);
      modelNativePlayer([A, B, C, D], 0);
      const release = deferredUrls();

      const reorder = reorderUpcomingNative([C, B, D]);
      await flush();
      nativeAutoAdvance();
      release();
      await reorder;

      const keys = nativeQueue.map((item) => item.id);
      expect(new Set(keys).size).toBe(keys.length);
      expect(keys).toEqual([A, B, D].map(trackKey));
      expect(nativeQueue[nativeIndex]!.id).toBe(trackKey(B));
      const s = useQueueStore.getState();
      expect(keys.slice(nativeIndex + 1)).toEqual(
        orderedQueueTracks(s)
          .slice(s.currentIndex + 1)
          .map(trackKey),
      );
    });

    it('re-adds the whole reordered list when native did not advance', async () => {
      modelNativePlayer([A, B, C, D], 0);
      const release = deferredUrls();

      const reorder = reorderUpcomingNative([C, B, D]);
      await flush();
      release();
      await reorder;

      expect(nativeQueue.map((item) => item.id)).toEqual([A, C, B, D].map(trackKey));
    });

    it('falls back to the whole list when the active track cannot be read', async () => {
      modelNativePlayer([A, B, C, D], 0);
      player.getActiveTrack!.mockRejectedValue(new Error('bridge down'));

      await reorderUpcomingNative([C, B, D]);

      expect(nativeQueue.map((item) => item.id)).toEqual([A, C, B, D].map(trackKey));
    });

    it('keeps a queued-twice copy of the playing track when native did not advance', async () => {
      modelNativePlayer([A, B, A], 0);

      await reorderUpcomingNative([A, B]);

      expect(nativeQueue.map((item) => item.id)).toEqual([A, A, B].map(trackKey));
    });
  });

  describe('reorderUpcomingNative coalescing a burst of reorder taps (#1735)', () => {
    function moveInStore(fromIndex: number, toIndex: number): readonly PlaybackTrack[] {
      return useQueueStore.getState().reorderQueue(fromIndex, toIndex);
    }

    function storedOrder(): string[] {
      return orderedQueueTracks(useQueueStore.getState()).map(trackKey);
    }

    beforeEach(() => {
      useQueueStore.getState().loadQueue([A, B, C, D], 0, null);
      modelNativePlayer([A, B, C, D], 0);
    });

    it('rebuilds the native tail once for three moves fired in one tick', async () => {
      await Promise.all([
        reorderUpcomingNative(moveInStore(1, FOURTH_ROW)),
        reorderUpcomingNative(moveInStore(1, THIRD_ROW)),
        reorderUpcomingNative(moveInStore(FOURTH_ROW, 1)),
      ]);

      expect(tailRebuilds).toBe(1);
      expect(nativeQueue.map((item) => item.id)).toEqual([A, B, D, C].map(trackKey));
      expect(nativeQueue.map((item) => item.id)).toEqual(storedOrder());
    });

    it('collapses moves made while a rebuild is in flight onto one trailing rebuild', async () => {
      const release = deferredUrls();

      const firstMove = reorderUpcomingNative(moveInStore(1, FOURTH_ROW));
      await flush();
      const duringRebuild = [
        reorderUpcomingNative(moveInStore(FOURTH_ROW, 1)),
        reorderUpcomingNative(moveInStore(THIRD_ROW, FOURTH_ROW)),
        reorderUpcomingNative(moveInStore(1, THIRD_ROW)),
      ];
      release();
      await Promise.all([firstMove, ...duringRebuild]);

      expect(tailRebuilds).toBe(LEADING_AND_TRAILING_REBUILDS);
      expect(nativeQueue.map((item) => item.id)).toEqual([A, D, B, C].map(trackKey));
      expect(nativeQueue.map((item) => item.id)).toEqual(storedOrder());
    });

    it('resolves a superseded caller only once native holds the newer order', async () => {
      const release = deferredUrls();

      const supersededMove = reorderUpcomingNative(moveInStore(1, FOURTH_ROW));
      await flush();
      void reorderUpcomingNative(moveInStore(1, THIRD_ROW));
      release();
      await supersededMove;

      expect(nativeQueue.map((item) => item.id)).toEqual([A, D, C, B].map(trackKey));
      expect(nativeQueue.map((item) => item.id)).toEqual(storedOrder());
    });
  });
});

describe('reorderUpcomingNative against the live store queue', () => {
  beforeEach(() => {
    installMemoryPort();
  });

  interface NativeItem {
    id: string;
  }
  const player = trackPlayerMocks;

  let nativeQueue: NativeItem[];
  let nativeIndex: number;

  function modelNativePlayer(items: readonly PlaybackTrack[], active: number): void {
    nativeQueue = items.map((t) => ({ id: trackKey(t) }));
    nativeIndex = active;
    player.add!.mockImplementation(async (added: NativeItem | NativeItem[], at?: number) => {
      const list = Array.isArray(added) ? added : [added];
      const position = at ?? nativeQueue.length;
      nativeQueue = [...nativeQueue.slice(0, position), ...list, ...nativeQueue.slice(position)];
    });
    player.getQueue!.mockImplementation(async () => nativeQueue);
    player.remove!.mockImplementation(async (index: number) => {
      nativeQueue = nativeQueue.filter((_, i) => i !== index);
    });
    player.removeUpcomingTracks!.mockImplementation(async () => {
      nativeQueue = nativeQueue.slice(0, nativeIndex + 1);
    });
    player.getActiveTrack!.mockImplementation(async () => nativeQueue[nativeIndex]);
    player.getActiveTrackIndex!.mockImplementation(async () => nativeIndex);
  }

  const deferredUrls = holdFirstUrlFetch;

  async function flush(): Promise<void> {
    for (let i = 0; i < FLUSH_TURNS; i++) await Promise.resolve();
  }

  const A = libraryTrackWithId('a');
  const B = libraryTrackWithId('b');
  const C = libraryTrackWithId('c');
  const D = libraryTrackWithId('d');
  const E = libraryTrackWithId('e');

  function nativeKeys(): string[] {
    return nativeQueue.map((item) => item.id);
  }

  afterEach(() => {
    for (const name of [
      'add',
      'remove',
      'getQueue',
      'removeUpcomingTracks',
      'getActiveTrack',
      'getActiveTrackIndex',
    ] as const) {
      restorePlayerDefault(name);
    }
    useQueueStore.getState().clearQueue();
  });

  describe('reorderUpcomingNative applies the live store queue at the lock (#2703)', () => {
    it('keeps native equal to the store when the user skips back during the slide', async () => {
      useQueueStore.getState().loadQueue([A, B, C, D], 1, null);
      modelNativePlayer([A, B, C, D], 1);
      const release = deferredUrls();

      const slide = reorderUpcomingNative([C, D]);
      await flush();
      nativeIndex = 0;
      useQueueStore.getState().syncCurrentIndex(0, trackKey(A));
      release();
      await slide;

      expect(nativeKeys()).toEqual(orderedQueueTracks(useQueueStore.getState()).map(trackKey));
    });

    it('keeps a track played next during the rebuild', async () => {
      useQueueStore.getState().loadQueue([A, B, C, D], 0, null);
      modelNativePlayer([A, B, C, D], 0);
      const release = deferredUrls();

      const slide = reorderUpcomingNative([B, C, D]);
      await flush();
      useQueueStore.getState().playNext(E);
      const insert = insertNativeTrackNext(useQueueStore, E, 1);
      release();
      await Promise.all([slide, insert]);

      expect(nativeKeys()).toEqual([A, E, B, C, D].map(trackKey));
    });

    it('does not re-add a track removed during the rebuild', async () => {
      useQueueStore.getState().loadQueue([A, B, C, D], 0, null);
      modelNativePlayer([A, B, C, D], 0);
      const release = deferredUrls();

      const slide = reorderUpcomingNative([B, C, D]);
      await flush();
      useQueueStore.getState().removeFromQueue(THIRD_ROW);
      await TrackPlayer.remove(THIRD_ROW);
      release();
      await slide;

      expect(nativeKeys()).toEqual([A, B, D].map(trackKey));
    });
  });

  describe('reorderUpcomingNative keeps the native queue whole when the rebuild cannot finish', () => {
    it('restores the previous upcoming tracks when the add rejects, and surfaces the failure', async () => {
      useQueueStore.getState().loadQueue([A, B, C, D], 0, null);
      modelNativePlayer([A, B, C, D], 0);
      const addError = new Error('bridge dropped');
      const realAdd = player.add!.getMockImplementation()!;
      player.add!.mockImplementationOnce(async () => {
        throw addError;
      });

      await expect(reorderUpcomingNative([C, B, D])).rejects.toBe(addError);

      expect(nativeKeys()).toEqual([A, B, C, D].map(trackKey));
      player.add!.mockImplementation(realAdd);
    });

    it('does not leave the queue emptied when the token goes stale after the remove', async () => {
      useQueueStore.getState().loadQueue([A, B, C, D], 0, null);
      modelNativePlayer([A, B, C, D], 0);
      const removeUpcoming = player.removeUpcomingTracks!.getMockImplementation()!;
      player.removeUpcomingTracks!.mockImplementationOnce(async () => {
        claimLoad();
        await removeUpcoming();
      });

      await reorderUpcomingNative([C, B, D]);

      expect(nativeKeys()).toEqual([A, B, C, D].map(trackKey));
    });
  });

  describe('refreshUpcomingPresign only marks the window when the rebuild applied', () => {
    beforeEach(() => {
      markPresignedFrom(0, 0);
    });

    it('re-presigns on the next refresh after a rebuild that went stale', async () => {
      const tracks = libraryTrackList(LONG_QUEUE_LENGTH);
      useQueueStore.getState().loadQueue(tracks, ADVANCED_INDEX, null);
      modelNativePlayer(tracks.slice(0, ADVANCED_INDEX + 1), ADVANCED_INDEX);
      const release = deferredUrls();

      const stale = refreshUpcomingPresign(ADVANCED_INDEX);
      await flush();
      claimLoad();
      release();
      await stale;
      installMemoryPort({ audioUrls: cdnAudioUrls(tracks.map((_, i) => `t${i}`)) });
      await refreshUpcomingPresign(ADVANCED_INDEX);

      expect(nativeQueue[21]).toMatchObject({ url: 'https://cdn.example/t21.mp3' });
    });

    it('skips the next refresh once a rebuild applied', async () => {
      const tracks = libraryTrackList(LONG_QUEUE_LENGTH);
      useQueueStore.getState().loadQueue(tracks, ADVANCED_INDEX, null);
      modelNativePlayer(tracks.slice(0, ADVANCED_INDEX + 1), ADVANCED_INDEX);

      installMemoryPort({ audioUrls: cdnAudioUrls(tracks.map((_, i) => `t${i}`)) });
      await refreshUpcomingPresign(ADVANCED_INDEX);
      const rebuiltTail = [...nativeQueue];
      player.removeUpcomingTracks!.mockClear();
      await refreshUpcomingPresign(ADVANCED_INDEX);

      expect(player.removeUpcomingTracks).not.toHaveBeenCalled();
      expect(nativeQueue).toEqual(rebuiltTail);
    });
  });
});

describe('loadNativeQueue presign window', () => {
  it('presigns only from startIndex while still adding the tracks before it', async () => {
    const tracks = ['a', 'b', 'c'].map(libraryTrackWithId);
    installMemoryPort({ audioUrls: cdnAudioUrls(['a', 'b', 'c']) });

    await loadNativeQueue(tracks, 1, { autoplay: false });

    const added = lastAddCall();
    expect(added.map((t) => t.id)).toEqual(tracks.map(trackKey));
    expect(added.map((t) => t.url)).toEqual([
      expect.not.stringContaining('cdn.example'),
      'https://cdn.example/b.mp3',
      'https://cdn.example/c.mp3',
    ]);
  });

  it('presigns the last track when startIndex is past the end', async () => {
    const tracks = ['a', 'b', 'c'].map(libraryTrackWithId);
    installMemoryPort({ audioUrls: cdnAudioUrls(['a', 'b', 'c']) });

    await loadNativeQueue(tracks, PAST_END_INDEX, { autoplay: false });

    const added = lastAddCall();
    expect(added.at(-1)?.url).toBe('https://cdn.example/c.mp3');
  });

  it('presigns from track 0 when startIndex is negative', async () => {
    const tracks = ['a', 'b', 'c'].map(libraryTrackWithId);
    installMemoryPort({ audioUrls: cdnAudioUrls(['a', 'b', 'c']) });

    await loadNativeQueue(tracks, -1, { autoplay: false });

    const added = lastAddCall();
    expect(added[0]?.url).toBe('https://cdn.example/a.mp3');
  });

  it('keeps auth headers on a library track before startIndex when only previews follow', async () => {
    const tracks = [libraryTrackWithId('a'), previewTrack()];
    installMemoryPort({}, { audioRequestHeaders: async () => ({ Authorization: 'Bearer tok' }) });

    await loadNativeQueue(tracks, 1, { autoplay: false });

    const added = lastAddCall();
    const headers = added[0]?.headers;
    expect(headers === undefined ? undefined : Object.keys(headers).length).toBeGreaterThan(0);
  });
});

describe('a tail rebuild that outlived the lock deadline', () => {
  const player = trackPlayerMocks;

  const A = libraryTrackWithId('a');
  const B = libraryTrackWithId('b');
  const C = libraryTrackWithId('c');
  const D = libraryTrackWithId('d');
  const E = libraryTrackWithId('e');

  let nativeQueue: { id: string }[];

  function modelNativePlayer(items: readonly PlaybackTrack[], active: number): void {
    nativeQueue = items.map((t) => ({ id: trackKey(t) }));
    player.add!.mockImplementation(async (added: NativeTrackRef | NativeTrackRef[]) => {
      nativeQueue = [...nativeQueue, ...(Array.isArray(added) ? added : [added])];
    });
    player.getQueue!.mockImplementation(async () => nativeQueue);
    player.removeUpcomingTracks!.mockImplementation(async () => {
      nativeQueue = nativeQueue.slice(0, active + 1);
    });
    player.getActiveTrack!.mockImplementation(async () => nativeQueue[active]);
    player.getActiveTrackIndex!.mockImplementation(async () => active);
  }

  beforeEach(() => {
    installMemoryPort();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
    for (const name of [
      'add',
      'getQueue',
      'removeUpcomingTracks',
      'getActiveTrack',
      'getActiveTrackIndex',
    ] as const) {
      restorePlayerDefault(name);
    }
    useQueueStore.getState().clearQueue();
  });

  describe('reorderUpcomingNative — a stalled getQueue that resumes after the next op started', () => {
    it('runs no remove or add itself and leaves the native tail equal to the store window', async () => {
      useQueueStore.getState().loadQueue([A, B, C, D], 1, null);
      modelNativePlayer([A, B, C, D], 1);
      let releaseStall!: () => void;
      const stalled = new Promise<{ id: string }[]>((resolve) => {
        releaseStall = () => resolve(nativeQueue);
      });
      player.getQueue!.mockImplementationOnce(() => stalled);

      const rebuild = reorderUpcomingNative([C, D]);
      const rebuildOutcome = rebuild.catch((err: unknown) => err);
      await jest.advanceTimersByTimeAsync(1);
      const next = withNativeQueue(async () => undefined);
      useQueueStore.getState().loadQueue([A, B, E], 1, null);

      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await next;
      releaseStall();
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await rebuildOutcome;

      expect(nativeQueue.map((n) => n.id)).toEqual([A, B, E].map(trackKey));
      expect(__player.calls('removeUpcomingTracks')).toHaveLength(1);
    });
  });

  describe('insertNativeTrackNext — a stalled getQueue that resumes after the next op started', () => {
    it('makes no add call', async () => {
      let releaseStall!: () => void;
      const stalled = new Promise<{ id: string }[]>((resolve) => {
        releaseStall = () => resolve([]);
      });
      player.getQueue!.mockImplementationOnce(() => stalled);

      const insert = insertNativeTrackNext(useQueueStore, A, 1);
      const insertOutcome = insert.catch((err: unknown) => err);
      await jest.advanceTimersByTimeAsync(1);
      const next = withNativeQueue(async () => undefined);

      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await next;
      releaseStall();
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await insertOutcome;

      expect(__player.calls('add')).toHaveLength(0);
    });
  });
  describe('the timeout reconcile — native has no active track', () => {
    it('makes no add call', async () => {
      useQueueStore.getState().loadQueue([A, B, C], 0, null);
      player.getActiveTrack!.mockImplementation(async () => undefined);
      player.getActiveTrackIndex!.mockImplementation(async () => undefined);
      player.getQueue!.mockImplementation(async () => []);

      const stuck = withNativeQueue(() => new Promise<void>(() => undefined));
      stuck.catch(() => undefined);
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS + 1);
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);

      expect(__player.calls('add')).toHaveLength(0);
    });
  });

  describe('the timeout reconcile against a hung native player', () => {
    function hangRemove(): void {
      player.removeUpcomingTracks!.mockImplementation(() => new Promise<void>(() => undefined));
    }

    it('issues at most one removeUpcomingTracks across six more deadlines', async () => {
      useQueueStore.getState().loadQueue([A, B, C], 0, null);
      modelNativePlayer([A, B, C], 0);
      hangRemove();

      withNativeQueue(() => new Promise<void>(() => undefined)).catch(() => undefined);
      for (let i = 0; i < SIX_MORE_DEADLINES_AND_ONE; i += 1) {
        await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      }

      expect(__player.calls('removeUpcomingTracks').length).toBeLessThanOrEqual(1);
    });

    it('queues one reconcile when several ops time out together', async () => {
      useQueueStore.getState().loadQueue([A, B, C], 0, null);
      modelNativePlayer([A, B, C], 0);
      hangRemove();

      for (let i = 0; i < CONCURRENT_HUNG_OPS; i += 1) {
        withNativeQueue(() => new Promise<void>(() => undefined)).catch(() => undefined);
      }
      for (let i = 0; i < MANY_DEADLINES; i += 1) {
        await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      }

      expect(__player.calls('removeUpcomingTracks').length).toBeLessThanOrEqual(1);
    });

    it('reconciles again for an op that times out after native recovers', async () => {
      useQueueStore.getState().loadQueue([A, B, C], 0, null);
      modelNativePlayer([A, B, C], 0);
      hangRemove();
      withNativeQueue(() => new Promise<void>(() => undefined)).catch(() => undefined);
      for (let i = 0; i < FEW_DEADLINES; i += 1) {
        await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      }
      const callsWhileHung = __player.calls('removeUpcomingTracks').length;

      modelNativePlayer([A, B, C], 0);
      withNativeQueue(() => new Promise<void>(() => undefined)).catch(() => undefined);
      for (let i = 0; i < FEW_DEADLINES; i += 1) {
        await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      }

      expect(callsWhileHung).toBeLessThanOrEqual(1);
      expect(__player.calls('removeUpcomingTracks').length).toBeGreaterThan(callsWhileHung);
    });
  });
});

describe('a failed presign leaves the presign window unmarked', () => {
  const QUEUE_LENGTH = 60;
  const SLIDE_INDEX = 20;
  const LOAD_THEN_FAILED_SLIDE_THEN_RETRY = 3;
  const FIRST_PRESIGN = 1;
  const SLIDE_PRESIGN = 2;
  const tracks = libraryTrackList(QUEUE_LENGTH);
  const signedUrls = cdnAudioUrls(tracks.map((_, i) => `t${i}`));

  function presignFailingOnCalls(failing: readonly number[]): () => number {
    const memory = createMemoryPlaybackPort({ audioUrls: signedUrls });
    let calls = 0;
    installMemoryPort(
      {},
      {
        fetchAudioUrls: (ids) => {
          calls += 1;
          if (failing.includes(calls)) return Promise.reject(new Error('presign 503'));
          return memory.fetchAudioUrls(ids);
        },
      },
    );
    return () => calls;
  }

  function lastAddedUrlOf(key: string): string | undefined {
    return addedTracks()
      .filter((t) => t.id === key)
      .at(-1)?.url;
  }

  beforeEach(() => {
    recordLogs();
    useQueueStore.getState().loadQueue(tracks, 0, null);
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('re-presigns the next track after a failed load presign instead of streaming it', async () => {
    presignFailingOnCalls([FIRST_PRESIGN]);
    await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, { autoplay: false });
    expect(lastAddedUrlOf('library:t2')).toBe(
      createMemoryPlaybackPort().audioStreamUrl(asTrackId('t2')),
    );

    useQueueStore.getState().skipToIndex(1);
    await refreshUpcomingPresign(1);

    expect(lastAddedUrlOf('library:t2')).toBe(signedUrls.t2?.url);
  });

  it('re-presigns on the next refresh after a slide whose presign failed', async () => {
    const presignCalls = presignFailingOnCalls([SLIDE_PRESIGN]);
    await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, { autoplay: false });
    useQueueStore.getState().skipToIndex(SLIDE_INDEX);
    await refreshUpcomingPresign(SLIDE_INDEX);
    expect(lastAddedUrlOf('library:t30')).toBe(
      createMemoryPlaybackPort().audioStreamUrl(asTrackId('t30')),
    );

    await refreshUpcomingPresign(SLIDE_INDEX);

    expect(presignCalls()).toBe(LOAD_THEN_FAILED_SLIDE_THEN_RETRY);
    expect(lastAddedUrlOf('library:t30')).toBe(signedUrls.t30?.url);
  });

  it('keeps skipping refreshes deep inside a window a successful presign marked', async () => {
    const presignCalls = presignFailingOnCalls([]);
    await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, { autoplay: false });

    useQueueStore.getState().skipToIndex(1);
    await refreshUpcomingPresign(1);

    expect(presignCalls()).toBe(1);
  });
});
