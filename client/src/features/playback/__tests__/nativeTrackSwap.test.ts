import { testQueue } from '@testing/fakes/playback/testQueue';
import { waitFor } from '@testing-library/react-native';
import { addedTracks, trackPlayerMocks } from '@testing/fakes/trackPlayerDouble';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';
import { callArg, fieldOf, parseJson } from '@testing/typedDoubles';

import type { ResolvedAudioUrl } from '@shared/apiClient';
import { asTrackId, trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks } from '@features/playback/core/queueTypes';
import type { PlaybackPort } from '@features/playback/ports/ports';
import {
  repairActiveToStreaming as repairActiveToStreamingIn,
  swapUpcomingToLocal as swapUpcomingToLocalIn,
} from '@features/playback/adapters/native/nativeTrackSwap';
import {
  resetPlaybackHealth,
  flushPlaybackHealth,
  testStores,
  createMemoryPlaybackPort,
  createTestSession,
  type MemoryPlaybackSeed,
} from '@features/playback/__tests__/fakes';
import { reconcileAfterQueueTimeouts } from '@features/playback/adapters/native/loadNativeTrack';
import { resetPlaybackForSignOut as resetPlaybackForSignOutIn } from '@features/playback/adapters/native/playbackService';
import type { Fence } from '@features/playback/adapters/native/nativeQueueLock';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { createTestPlaybackHttp } from '@testing/testApi';
import {
  libraryTrack,
  previewTrack,
  libraryTrackWithId,
  cdnAudioUrls,
} from '@features/playback/__tests__/fixtures';
import { signInTestUser } from '@testing/signInTestUser';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { EVENT_ROUTES } from '@testing/eventRoutes';

const NATIVE_QUEUE_OP_TIMEOUT_MS = 15_000;
const ADD_ATTEMPTS_WITH_LOCAL_THEN_STREAM = 2;

interface HeldOpen {
  release: () => void;
  stalled: Promise<void>;
}

let session: NativeSession;
let stopReconciling: (() => void) | null = null;

interface NativeEntry {
  id: string;
  url: string;
}

function startSessionOver(port: PlaybackPort): PlaybackPort {
  stopReconciling?.();
  session = createTestSession(port);
  stopReconciling = reconcileAfterQueueTimeouts(session, testQueue);
  return port;
}

beforeEach(async () => {
  await signInTestUser();
  startSessionOver(createTestPlaybackHttp({ pinnedUri: () => undefined }));
});

const { __http } = require('@testing/doubles/fetch.js');
const HEALTH_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;

function installMemoryPort(
  seed: MemoryPlaybackSeed = {},
  override: Partial<PlaybackPort> = {},
): PlaybackPort {
  return startSessionOver({ ...createMemoryPlaybackPort(seed), ...override });
}

afterEach(() => {
  stopReconciling?.();
  stopReconciling = null;
});

function repairActiveToStreaming(track: PlaybackTrack): Promise<void> {
  return repairActiveToStreamingIn(session, track);
}

function swapUpcomingToLocal(track: PlaybackTrack, uri: string) {
  return swapUpcomingToLocalIn(session, track, uri);
}

function wasSwappedToLocal(trackId: ReturnType<typeof asTrackId>): boolean {
  return session.swaps.has(trackId);
}

function forgetAllSwaps(): void {
  session.swaps.clear();
}

function withNativeQueue<T>(op: (fence: Fence) => Promise<T>): Promise<T> {
  return session.queueLock.run(op);
}

function resetPlaybackForSignOut(queue: typeof testQueue): Promise<void> {
  return resetPlaybackForSignOutIn(session, queue);
}

const nativePlayer = trackPlayerMocks;
const STUBBED_PLAYER_METHODS = [
  'add',
  'getActiveTrackIndex',
  'getQueue',
  'load',
  'play',
  'remove',
] as const;
const defaultPlayerImpls = new Map(
  STUBBED_PLAYER_METHODS.map((name) => [name, nativePlayer[name]!.getMockImplementation()]),
);

function restorePlayerDefault(name: (typeof STUBBED_PLAYER_METHODS)[number]): void {
  nativePlayer[name]!.mockReset().mockImplementation(defaultPlayerImpls.get(name));
}

beforeEach(() => {
  for (const name of STUBBED_PLAYER_METHODS) restorePlayerDefault(name);
});

describe('a native load failure surfaces a PlaybackError', () => {
  const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

  beforeEach(() => {
    testStores().error.getState().clear();
  });

  describe('repairActiveToStreaming — a native load failure surfaces a PlaybackError', () => {
    it('reports the failing track when TrackPlayer.load throws', async () => {
      const track = previewTrack({
        source: { kind: 'preview', previewUrl: 'https://cdn.example/preview.mp3' },
      });
      __player.failNext('load', new Error('native load failed'));

      await repairActiveToStreaming(track);

      expect(testStores().error.getState().key).toBe(trackKey(track));
      expect(testStores().error.getState().message).toBe('Could not load this track');
    });

    it('reports the failing track when TrackPlayer.play throws after a successful load', async () => {
      const track = previewTrack({
        source: { kind: 'preview', previewUrl: 'https://cdn.example/preview.mp3' },
      });
      __player.failNext('play', new Error('native play failed'));

      await repairActiveToStreaming(track);

      expect(testStores().error.getState().key).toBe(trackKey(track));
      expect(testStores().error.getState().message).toBe('Could not load this track');
    });

    it('leaves the error store clean when load and play both succeed', async () => {
      const track = previewTrack({
        source: { kind: 'preview', previewUrl: 'https://cdn.example/preview.mp3' },
      });

      await repairActiveToStreaming(track);

      expect(testStores().error.getState().key).toBeNull();
      expect(testStores().error.getState().message).toBeNull();
    });
  });
});

describe('swapping an upcoming slot to a cached file', () => {
  const player = trackPlayerMocks;

  interface NativeEntry {
    id: string;
    url: string;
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

  let logged: RecordedLogs;

  beforeEach(() => {
    forgetAllSwaps();
    testStores().error.getState().clear();
    testQueue.getState().clearQueue();
    logged = recordLogs();
  });

  afterEach(() => {
    for (const name of ['getQueue', 'remove', 'add'] as const) restorePlayerDefault(name);
  });

  describe('swapUpcomingToLocal — replacing an upcoming native slot with a cached file', () => {
    it('does nothing when the track is not an upcoming slot', async () => {
      const track = libraryTrack({ title: 'Track trk-1' });
      player.getQueue.mockResolvedValueOnce([{ id: 'library:other' }]);

      await swapUpcomingToLocal(track, 'file:///cache/trk-1.mp3');

      expect(player.remove).not.toHaveBeenCalled();
      expect(player.add).not.toHaveBeenCalled();
      expect(wasSwappedToLocal(asTrackId('trk-1'))).toBe(false);
    });

    it('removes the upcoming slot and refills it with the local file, marking it swapped', async () => {
      const track = libraryTrack({ title: 'Track trk-1' });
      player.getQueue.mockResolvedValueOnce([{ id: 'library:active' }, { id: trackKey(track) }]);

      await swapUpcomingToLocal(track, 'file:///cache/trk-1.mp3');

      expect(player.remove).toHaveBeenCalledWith(1);
      expect(callArg(player.add, 0, 0)).toMatchObject({ url: 'file:///cache/trk-1.mp3' });
      expect(callArg(player.add, 0, 1)).toBe(1);
      expect(wasSwappedToLocal(asTrackId('trk-1'))).toBe(true);
    });

    it('swaps a slot sitting at index 0 when there is no active track yet', async () => {
      const track = libraryTrack({ title: 'Track trk-1' });
      player.getQueue.mockResolvedValueOnce([{ id: trackKey(track) }]);

      await swapUpcomingToLocal(track, 'file:///cache/trk-1.mp3');

      expect(player.remove).toHaveBeenCalledWith(0);
      expect(callArg(player.add, 0, 1)).toBe(0);
    });

    it('falls through to a streaming re-add when the local re-add fails, without surfacing an error', async () => {
      const track = previewTrack({ title: 'A Preview' });
      player.getQueue.mockResolvedValueOnce([{ id: 'library:active' }, { id: trackKey(track) }]);
      player.add.mockRejectedValueOnce(new Error('local add failed'));

      await swapUpcomingToLocal(track, 'file:///cache/p.mp3');

      expect(player.add).toHaveBeenCalledTimes(ADD_ATTEMPTS_WITH_LOCAL_THEN_STREAM);
      expect(testStores().error.getState().key).toBeNull();
    });

    it('surfaces a PlaybackError only when the streaming re-add also fails', async () => {
      const track = previewTrack({ title: 'A Preview' });
      player.getQueue.mockResolvedValueOnce([{ id: 'library:active' }, { id: trackKey(track) }]);
      player.add.mockRejectedValueOnce(new Error('local add failed'));
      player.add.mockRejectedValueOnce(new Error('streaming add failed'));

      await swapUpcomingToLocal(track, 'file:///cache/p.mp3');

      expect(testStores().error.getState().key).toBe(trackKey(track));
      expect(testStores().error.getState().message).toBe('Could not load this track');
    });
  });

  describe('swapUpcomingToLocal — the outcome it reports', () => {
    it('reports skipped when the track is not an upcoming slot', async () => {
      player.getQueue.mockResolvedValueOnce([{ id: 'library:other' }]);

      await expect(swapUpcomingToLocal(libraryTrack(), 'file:///cache/a.mp3')).resolves.toBe(
        'skipped',
      );
    });

    it('reports swapped when the local file is added', async () => {
      const track = libraryTrack({ title: 'Track trk-1' });
      player.getQueue.mockResolvedValueOnce([{ id: 'library:active' }, { id: trackKey(track) }]);

      await expect(swapUpcomingToLocal(track, 'file:///cache/trk-1.mp3')).resolves.toBe('swapped');
    });

    it('reports streaming and warns redacted when the local add fails', async () => {
      const track = previewTrack({ title: 'A Preview' });
      player.getQueue.mockResolvedValueOnce([{ id: 'library:active' }, { id: trackKey(track) }]);
      player.add.mockRejectedValueOnce(new Error('local add failed'));

      await expect(swapUpcomingToLocal(track, 'file:///cache/p.mp3')).resolves.toBe('streaming');

      expect(logged.warnings).toContainEqual([
        '[playback] swap local add failed',
        expect.objectContaining({ trackId: trackKey(track) }),
      ]);
    });

    it('reports failed when the streaming add fails too', async () => {
      const track = previewTrack({ title: 'A Preview' });
      player.getQueue.mockResolvedValueOnce([{ id: 'library:active' }, { id: trackKey(track) }]);
      player.add.mockRejectedValueOnce(new Error('local add failed'));
      player.add.mockRejectedValueOnce(new Error('streaming add failed'));

      await expect(swapUpcomingToLocal(track, 'file:///cache/p.mp3')).resolves.toBe('failed');
    });
  });

  describe('swapUpcomingToLocal — when both re-adds of the emptied slot fail', () => {
    it('holds the original entry again, leaving native aligned with the queue store', async () => {
      const active = libraryTrack({ title: 'Now Playing' });
      const track = previewTrack({ title: 'A Preview' });
      testQueue.getState().loadQueue([active, track], 0, null);
      const nativeQueue = modelNativeQueue([active, track]);
      const beforeSwap = [...nativeQueue];
      player.add.mockRejectedValueOnce(new Error('local add failed'));
      player.add.mockRejectedValueOnce(new Error('streaming add failed'));

      await swapUpcomingToLocal(track, 'file:///cache/p.mp3');

      expect(nativeQueue).toEqual(beforeSwap);
      expect(nativeQueue.map((entry) => entry.id)).toEqual(
        orderedQueueTracks(testQueue.getState()).map(trackKey),
      );
    });

    it('traces the track left missing when putting the original entry back also fails', async () => {
      const track = previewTrack({ title: 'A Preview' });
      const nativeQueue = modelNativeQueue([libraryTrack({ title: 'Now Playing' }), track]);
      player.add.mockRejectedValueOnce(new Error('local add failed'));
      player.add.mockRejectedValueOnce(new Error('streaming add failed'));
      player.add.mockRejectedValueOnce(new Error('restoring add failed'));

      await swapUpcomingToLocal(track, 'file:///cache/p.mp3');

      expect(nativeQueue.map((entry) => entry.id)).toEqual([trackKey(libraryTrack())]);
      expect(logged.warnings).toContainEqual([
        '[playback] swap slot restore failed',
        expect.objectContaining({ trackId: trackKey(track) }),
      ]);
    });
  });
});

describe('presign failure trace', () => {
  const player = trackPlayerMocks;

  let logged: RecordedLogs;

  beforeEach(() => {
    forgetAllSwaps();
    testQueue.getState().clearQueue();
    installMemoryPort({ audioUrls: cdnAudioUrls(['t1']) });
    player.getQueue.mockResolvedValue([]);
    logged = recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  describe('repairActiveToStreaming — presign failure trace', () => {
    it('logs the track it could not presign and still repairs to an authenticated stream', async () => {
      const boom = new Error('presign 503');
      installMemoryPort(
        {},
        {
          fetchAudioUrls: () => Promise.reject(boom),
          audioRequestHeaders: async () => ({ Authorization: 'Bearer tok' }),
        },
      );

      await repairActiveToStreaming(libraryTrackWithId('t1'));

      expect(logged.warnings).toContainEqual([
        '[playback] presign failed',
        {
          trackIds: ['t1'],
          error: { kind: 'unknown', message: 'presign 503' },
        },
      ]);
      expect(callArg(player.load, 0, 0)).toMatchObject({
        headers: { Authorization: 'Bearer tok' },
      });
    });
  });
});

describe('sign-out racing a streaming repair', () => {
  const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

  const A_TRACK = libraryTrackWithId('trk-of-a');

  function heldPresign() {
    let release!: (v: ResolvedAudioUrl[]) => void;
    const gate = new Promise<ResolvedAudioUrl[]>((resolve) => {
      release = resolve;
    });
    installMemoryPort({}, { fetchAudioUrls: () => gate });
    return (url: string) => release([{ trackId: asTrackId('trk-of-a'), url, version: 'v1' }]);
  }

  describe('streaming repair in flight at sign-out (#2704)', () => {
    it('does not load or play the previous user track after the reset', async () => {
      const resolvePresign = heldPresign();
      const repair = repairActiveToStreaming(A_TRACK);
      await resetPlaybackForSignOut(testQueue);
      resolvePresign('https://cdn.example/a.mp3');
      await repair;

      expect(__player.calls('load')).toHaveLength(0);
      expect(__player.calls('play')).toHaveLength(0);
    });

    it('a repair started after sign-out still loads and plays', async () => {
      await resetPlaybackForSignOut(testQueue);
      heldPresign()('https://cdn.example/a.mp3');
      await repairActiveToStreaming(A_TRACK);

      expect(__player.calls('load')).toHaveLength(1);
      expect(__player.calls('play')).toHaveLength(1);
    });
  });
});

describe('swap-path presign health tally', () => {
  beforeEach(() => {
    recordLogs();
    resetPlaybackHealth();
    __http.reply(HEALTH_ROUTE, { status: HTTP_ACCEPTED });
  });

  it('counts a swap-path presign failure', async () => {
    installMemoryPort({}, { fetchAudioUrls: () => Promise.reject(new Error('presign 503')) });
    await repairActiveToStreaming(libraryTrackWithId('t1'));
    flushPlaybackHealth();
    await waitFor(() => expect(__http.countFor(HEALTH_ROUTE)).toBe(1));
    expect(fieldOf(parseJson(__http.last().body), 'payload')).toMatchObject({
      presign_failed: 1,
    });
  });
});

describe('native slot ops that outlived the lock deadline', () => {
  const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));
  const player = trackPlayerMocks;
  const RECONCILE_METHODS = ['getActiveTrack', 'removeUpcomingTracks'] as const;
  const defaultReconcileImpls = new Map(
    RECONCILE_METHODS.map((name) => [name, player[name]!.getMockImplementation()]),
  );

  beforeEach(() => {
    jest.useFakeTimers();
    forgetAllSwaps();
  });

  afterEach(() => {
    jest.useRealTimers();
    for (const name of RECONCILE_METHODS) {
      player[name]!.mockReset().mockImplementation(defaultReconcileImpls.get(name));
    }
    for (const name of [
      'getQueue',
      'getActiveTrackIndex',
      'remove',
      'add',
      'load',
      'play',
    ] as const) {
      restorePlayerDefault(name);
    }
    testQueue.getState().clearQueue();
  });

  function holdOpenPastDeadline(): HeldOpen {
    let release!: () => void;
    const stalled = new Promise<void>((resolve) => {
      release = resolve;
    });
    return { release, stalled };
  }

  describe('swapUpcomingToLocal — a remove that resumes after the next op started', () => {
    it('adds nothing late and the reconcile puts the removed slot back', async () => {
      const active = libraryTrack({ title: 'Active' });
      const upcoming = libraryTrack({
        title: 'Upcoming',
        source: { kind: 'library', trackId: asTrackId('trk-2') },
      });
      testQueue.getState().loadQueue([active, upcoming], 0, null);
      const native: { id: string; url: string }[] = [active, upcoming].map((t) => ({
        id: trackKey(t),
        url: 'https://s/x',
      }));
      player.getQueue!.mockImplementation(async () => [...native]);
      player.getActiveTrackIndex!.mockImplementation(async () => 0);
      player.getActiveTrack!.mockImplementation(async () => native[0]);
      player.removeUpcomingTracks!.mockImplementation(async () => {
        native.splice(1);
      });
      player.add!.mockImplementation(async (added: NativeEntry | NativeEntry[]) => {
        native.push(...[added].flat());
      });
      const { release, stalled } = holdOpenPastDeadline();
      player.remove!.mockImplementation(async (index: number) => {
        native.splice(index, 1);
        await stalled;
      });

      const swap = swapUpcomingToLocal(upcoming, 'file:///cache/trk-2.mp3');
      const swapOutcome = swap.catch((err: unknown) => err);
      await jest.advanceTimersByTimeAsync(1);
      const next = withNativeQueue(async () => undefined);
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await next;
      release();
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await swapOutcome;

      expect(native.map((n) => n.id)).toEqual([active, upcoming].map(trackKey));
      const addedUrls = addedTracks().map((entry) => entry.url);
      expect(addedUrls).not.toContain('file:///cache/trk-2.mp3');
    });
  });

  describe('repairActiveToStreaming — an active-track lookup that resumes after the next op started', () => {
    it('makes no load or play call', async () => {
      const track = previewTrack({
        source: { kind: 'preview', previewUrl: 'https://cdn.example/preview.mp3' },
      });
      const { release, stalled } = holdOpenPastDeadline();
      player.getActiveTrack!.mockImplementationOnce(async () => {
        await stalled;
        return undefined;
      });

      const repair = repairActiveToStreaming(track);
      const repairOutcome = repair.catch((err: unknown) => err);
      await jest.advanceTimersByTimeAsync(1);
      const next = withNativeQueue(async () => undefined);
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await next;
      release();
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      await repairOutcome;

      expect(__player.calls('load')).toHaveLength(0);
      expect(__player.calls('play')).toHaveLength(0);
    });
  });

  describe('repairActiveToStreaming — a load that resolves after the lock deadline', () => {
    it('reports a PlaybackError for the track instead of leaving it loaded and paused', async () => {
      testStores().error.getState().clear();
      const track = previewTrack({
        source: { kind: 'preview', previewUrl: 'https://cdn.example/preview.mp3' },
      });
      const { release, stalled } = holdOpenPastDeadline();
      player.load!.mockImplementationOnce(async () => {
        await stalled;
      });

      const repair = repairActiveToStreaming(track);
      const repairOutcome = repair.catch((err: unknown) => err);
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      release();
      await jest.advanceTimersByTimeAsync(1);
      await repairOutcome;

      const played = __player.calls('play').length > 0;
      const reported = testStores().error.getState().key === trackKey(track);
      expect(played || reported).toBe(true);
    });
  });

  describe('repairActiveToStreaming — a deadline that passed before the swap flag is touched', () => {
    it('leaves wasSwappedToLocal unchanged', async () => {
      const active = libraryTrack({ title: 'Active' });
      const upcoming = libraryTrack({
        title: 'Upcoming',
        source: { kind: 'library', trackId: asTrackId('trk-2') },
      });
      const native = [active, upcoming].map((t) => ({ id: trackKey(t), url: 'https://s/x' }));
      player.getQueue!.mockImplementation(async () => [...native]);
      player.getActiveTrackIndex!.mockImplementation(async () => 0);
      await swapUpcomingToLocal(upcoming, 'file:///cache/trk-2.mp3');
      expect(wasSwappedToLocal(asTrackId('trk-2'))).toBe(true);
      const { release, stalled } = holdOpenPastDeadline();
      player.getActiveTrack!.mockImplementationOnce(async () => {
        await stalled;
        return undefined;
      });

      const repairOutcome = repairActiveToStreaming(upcoming).catch((err: unknown) => err);
      await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
      release();
      await jest.advanceTimersByTimeAsync(1);
      await repairOutcome;

      expect(wasSwappedToLocal(asTrackId('trk-2'))).toBe(true);
      expect(__player.calls('load')).toHaveLength(0);
    });
  });
});
