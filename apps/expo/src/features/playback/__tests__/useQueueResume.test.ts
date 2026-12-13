import { testQueue as useQueueStore } from '@testing/fakes/playback/testQueue';
import { act, renderHook as renderHookBare } from '@testing-library/react-native';
import TrackPlayer from 'react-native-track-player';
import type { WireSchemas } from '@shared/wire';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';

import { signInTestUser } from '@testing/signInTestUser';
import {
  type AcquisitionStatus,
  type TrackResponse,
  asTrackId,
  trackKey,
  type PlaybackTrack,
} from '@shared/catalog';
import { orderedQueueTracks } from '@features/playback/core/queueTypes';
import type {
  ResolvedAudioUrl,
  QueueSourceRequestWire,
  QueueSourceWire,
  QueueStateResponse,
  SaveQueueStateRequest,
} from '@shared/apiClient';
import type { QueueToSave } from '@features/playback/core/savedQueue';
import {
  parseQueueState,
  queueRejection,
  toLibraryTrack,
  toSavedQueue,
  toWireQueue,
} from '@features/playback/adapters/http/mapping';
import { runSignOutCleanups } from '@testing/test/services';
import { ApiError, NetworkError } from '@shared/failure';

import { useQueueResume } from '@features/playback/view/queue/useResume';
import {
  loadNativeQueue as loadNativeQueueOn,
  type LoadNativeTrackOptions,
} from '@features/playback/adapters/native/loadNativeTrack';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { createTrackPlayerPlayback } from '@features/playback/adapters/native/trackPlayerPlayback';
import type { PlaybackPort } from '@features/playback/ports/ports';
import {
  resetPlaybackHealth,
  flushPlaybackHealth,
  testStores,
  createMemoryPlaybackPort,
  createTestSession,
  playerContext,
} from '@features/playback/__tests__/fakes';
import {
  libraryTrack,
  libraryTrackWithId,
  previewTrack,
} from '@features/playback/__tests__/fixtures';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import {
  driveAppState,
  type AppStateDriver,
} from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { flushPromises } from '@testing/flushPromises';
import { trackResponseFactory } from '@testing/factories';
import { mocksOf, parseJson, pick } from '@testing/typedDoubles';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

let currentPort: PlaybackPort;
let session: NativeSession;

function renderHook<T>(callback: () => T) {
  const native = createTrackPlayerPlayback(session, useQueueStore);
  return renderHookBare(callback, {
    wrapper: playerContext(native, undefined, currentPort),
  });
}

function loadNativeQueue(
  tracks: Parameters<typeof loadNativeQueueOn>[1],
  startIndex: number,
  options?: LoadNativeTrackOptions,
): Promise<void> {
  return loadNativeQueueOn(session, tracks, startIndex, options);
}

const { __http } = require('@testing/doubles/fetch.js');

const EVENTS_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;
const LONG_FLUSH_TURNS = 40;
const MEDIUM_FLUSH_TURNS = 20;
const LONGEST_FLUSH_TURNS = 60;
const TWO_TRACKS = 2;
const THREE_TRACKS = 3;
const FOUR_TRACKS = 4;
const THIRD_ROW = 2;
const FOURTH_ROW = 3;
const NON_STRING_ID = 7;
const MS_PER_SECOND = 1000;
const SAVED_POSITION_S = 5;
const SAVED_POSITION_MS = SAVED_POSITION_S * MS_PER_SECOND;
const LOADED_POSITION_S = 42;
const EARLY_POSITION_S = 7;
const SECOND_POSITION_S = 50;
const THIRD_POSITION_S = 60;
const FOURTH_POSITION_S = 70;
const SHUFFLE_POSITION_S = 33;
const LATE_POSITION_S = 99;
const SAVE_INTERVAL_MS = 15_000;
const TWO_PUTS = 2;
const TWO_SAVES = 2;
const HUGE_QUEUE_LENGTH = 12_000;
const MIDDLE_INDEX = 6_000;
const LAST_INDEX = HUGE_QUEUE_LENGTH - 1;
const SAVED_IDS_CAP = 10_000;

interface LibraryPage {
  items: TrackResponse[];
  truncated: boolean;
}

interface PlayingCopy {
  index: number;
  ids: string[];
}

interface SentEvent {
  type: string;
  payload: Record<string, unknown>;
}

async function sentEvents(): Promise<SentEvent[]> {
  await act(async () => {
    await flushPromises();
  });
  const requests: { path: string; body: string }[] = __http.requests;
  return requests
    .filter((request) => isEventPath(request.path))
    .map((request) => parseJson(request.body));
}

const getQueueState = jest.fn();
const saveQueueState = jest.fn(async (_body: SaveQueueStateRequest): Promise<void> => undefined);
const getAllTracks = jest.fn<Promise<{ items: TrackResponse[]; truncated: boolean }>, []>();
const getTracks = jest.fn();
const fetchAudioUrls = jest.fn(async (): Promise<ResolvedAudioUrl[]> => []);

function sourceAsServed(source: QueueSourceRequestWire | undefined): QueueSourceWire | undefined {
  if (source === undefined) return undefined;
  switch (source.kind) {
    case 'library':
      return { kind: 'library' };
    case 'playlist': {
      const playlist = { kind: 'playlist', playlist_id: source.playlist_id ?? '' } as const;
      return source.name === undefined ? playlist : { ...playlist, name: source.name };
    }
    case 'search': {
      const search = { kind: 'search' } as const;
      return source.query === undefined ? search : { ...search, query: source.query };
    }
    default: {
      const unrecognized: never = source.kind;
      return unrecognized;
    }
  }
}

function repeatModeAsServed(mode: string): QueueStateResponse['repeat_mode'] {
  if (mode === 'all' || mode === 'one') return mode;
  return 'off';
}

function queueStateAsServed(body: SaveQueueStateRequest): QueueStateResponse {
  const { source: requested, ...rest } = body;
  const source = sourceAsServed(requested);
  return {
    ...rest,
    repeat_mode: repeatModeAsServed(body.repeat_mode),
    ...(source ? { source } : undefined),
  };
}

const wiredPort: PlaybackPort = {
  ...createMemoryPlaybackPort(),
  getQueueState: async () => {
    const parsed = parseQueueState(await getQueueState());
    return parsed.ok ? { ok: true, value: toSavedQueue(parsed.value) } : parsed;
  },
  saveQueueState: async (queue) => {
    try {
      await saveQueueState(toWireQueue(queue));
    } catch (err: unknown) {
      throw queueRejection(err) ?? err;
    }
  },
  getAllTracks: async () => {
    const { items, truncated } = await getAllTracks();
    return { items: items.map(toLibraryTrack), truncated };
  },
  fetchAudioUrls,
};

beforeEach(() => {
  currentPort = wiredPort;
  session = createTestSession(currentPort);
});

const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

const STUBBED_PLAYER_METHODS = [
  'add',
  'getActiveTrack',
  'getProgress',
  'reset',
  'seekTo',
  'skip',
] as const;
const nativePlayer = mocksOf(TrackPlayer, STUBBED_PLAYER_METHODS);
const defaultPlayerImpls = new Map(
  STUBBED_PLAYER_METHODS.map((name) => [name, nativePlayer[name]!.getMockImplementation()]),
);

beforeEach(async () => {
  useQueueStore.getState().setRepeatMode('off');
  await signInTestUser();
  __http.reset();
  __http.reply(EVENTS_ROUTE, { status: HTTP_ACCEPTED });
  resetPlaybackHealth();
  for (const name of STUBBED_PLAYER_METHODS) {
    nativePlayer[name]!.mockReset().mockImplementation(defaultPlayerImpls.get(name));
  }
});

describe('restoring the saved queue', () => {
  beforeEach(() => {
    getQueueState.mockReset();
    saveQueueState.mockReset().mockImplementation(async () => undefined);
    fetchAudioUrls.mockReset().mockImplementation(async () => []);
  });

  const mockedGetQueueState = getQueueState;
  const mockedGetTracks = getTracks;
  const mockedGetAllTracks = getAllTracks;

  function trackResponse(
    id: string,
    acquisitionStatus: AcquisitionStatus = 'ready',
  ): TrackResponse {
    return trackResponseFactory.build({
      id: asTrackId(id),
      title: `Title ${id}`,
      artist: 'Artist',
      album: null,
      duration_seconds: 200,
      added_at: '2026-01-01T00:00:00Z',
      acquisition_status: acquisitionStatus,
      artwork_url: null,
      failure_reason: null,
      year: null,
      genre: null,
      track_number: null,
      album_artist: null,
      isrc: null,
    });
  }

  function validWire(): Record<string, unknown> {
    return {
      track_ids: ['x', 'y'],
      current_index: 1,
      position_ms: 5000,
      shuffled: false,
      repeat_mode: 'off',
      source: { kind: 'playlist', playlist_id: 'p1', name: 'Chill' },
      natural_order: ['x', 'y'],
    };
  }

  async function settlePendingWork(): Promise<void> {
    await act(async () => {
      for (let i = 0; i < LONG_FLUSH_TURNS; i++) await Promise.resolve();
    });
  }

  async function settleRestore(): Promise<void> {
    renderHook(() => useQueueResume());
    await settlePendingWork();
  }

  async function restore(body: unknown): Promise<void> {
    mockedGetQueueState.mockResolvedValue(body);
    await settleRestore();
  }

  let logged: RecordedLogs;

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
    mockedGetQueueState.mockReset();
    mockedGetTracks.mockReset();
    mockedGetAllTracks.mockReset().mockResolvedValue({
      items: ['x', 'y'].map((id) => trackResponse(id)),
      truncated: false,
    });
    logged = recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  function warnedMalformed(): boolean {
    return logged.warnings.some(([message]) =>
      String(message).includes('rejected a malformed saved queue state'),
    );
  }

  describe('useQueueResume restore — queue-state parse boundary', () => {
    it('restores a well-formed saved queue without warning', async () => {
      await restore(validWire());

      const s = useQueueStore.getState();
      expect(s.tracks).toHaveLength(TWO_TRACKS);
      expect(s.currentIndex).toBe(1);
      expect(s.source).toEqual({ kind: 'playlist', playlistId: 'p1', name: 'Chill' });
      expect(logged.warnings).toEqual([]);
    });

    it('restores the saved queue with no source when source.kind is unrecognized', async () => {
      await restore({ ...validWire(), source: { kind: 'album' } });

      const s = useQueueStore.getState();
      expect(s.tracks).toHaveLength(TWO_TRACKS);
      expect(s.currentIndex).toBe(1);
      expect(s.source).toBeNull();
      expect(warnedMalformed()).toBe(false);
    });

    it.each<[string, (w: Record<string, unknown>) => unknown]>([
      ['missing track_ids', ({ track_ids: _drop, ...rest }) => rest],
      ['non-array track_ids', (w) => ({ ...w, track_ids: 'x,y' })],
      ['non-string track id', (w) => ({ ...w, track_ids: ['x', NON_STRING_ID] })],
      ['fractional current_index', (w) => ({ ...w, current_index: 0.5 })],
      ['negative current_index', (w) => ({ ...w, current_index: -1 })],
      ['string current_index', (w) => ({ ...w, current_index: '1' })],
      ['non-array natural_order', (w) => ({ ...w, natural_order: { 0: 'x' } })],
      ['non-object body', () => 'queue'],
    ])('rejects and logs a response with %s, restoring nothing', async (_label, mutate) => {
      await restore(mutate(validWire()));

      expect(warnedMalformed()).toBe(true);
      expect(mockedGetAllTracks).not.toHaveBeenCalled();
      const s = useQueueStore.getState();
      expect(s.tracks).toHaveLength(0);
      expect(s.source).toBeNull();
    });

    it('accepts a legacy row with no natural_order by rebuilding from the play order', async () => {
      const legacy = validWire();
      delete legacy.natural_order;
      await restore({ ...legacy, source: null });

      const s = useQueueStore.getState();
      expect(s.tracks).toHaveLength(TWO_TRACKS);
      expect(s.currentIndex).toBe(1);
      expect(logged.warnings).toEqual([]);
    });
  });

  describe('useQueueResume restore — a failure names its stage and carries the error', () => {
    function restoreFailureFields(): unknown {
      const call = logged.warnings.find(
        ([message]) => message === '[playback] failed to restore the saved queue',
      );
      return call?.[1];
    }

    it('blames the fetch stage when reading the saved queue state throws', async () => {
      const offline = new Error('network down');
      mockedGetQueueState.mockRejectedValue(offline);

      await settleRestore();

      expect(restoreFailureFields()).toEqual({
        stage: 'fetch',
        error: { kind: 'unknown', message: 'network down' },
      });
    });

    it('blames the tracks stage when the library read behind rehydration throws', async () => {
      const unavailable = new Error('tracks 503');
      mockedGetAllTracks.mockRejectedValue(unavailable);

      await restore(validWire());

      expect(restoreFailureFields()).toEqual({
        stage: 'tracks',
        error: { kind: 'unknown', message: 'tracks 503' },
      });
    });

    it('blames the native stage when handing the rebuilt queue to the player throws', async () => {
      const addRejected = new Error('native add rejected');
      __player.failNext('add', addRejected);

      await restore(validWire());

      expect(restoreFailureFields()).toEqual({
        stage: 'native',
        error: { kind: 'unknown', message: 'native add rejected' },
      });
    });
  });

  describe('useQueueResume restore — an unbacked placeholder is taken back down', () => {
    function savedWithCurrentTrack(): Record<string, unknown> {
      return {
        ...validWire(),
        current_track: pick(
          trackResponseFactory.build({
            id: asTrackId('y'),
            title: 'Title y',
            artist: 'Artist',
            artwork_url: null,
            duration_seconds: 200,
            acquisition_status: 'ready',
          }),
          ['id', 'title', 'artist', 'artwork_url', 'duration_seconds', 'acquisition_status'],
        ),
      };
    }

    function clearedPlaceholderFields(): unknown {
      const call = logged.warnings.find(
        ([message]) => message === '[playback] cleared the unbacked resume placeholder',
      );
      return call?.[1];
    }

    function expectNothingPlaying(): void {
      const s = useQueueStore.getState();
      expect(s.currentTrack()).toBeNull();
      expect(s.tracks).toHaveLength(0);
      expect(__player.calls('add')).toHaveLength(0);
    }

    it('clears the placeholder it showed when the library fetch comes back empty', async () => {
      let resolveLibrary!: (page: LibraryPage) => void;
      mockedGetAllTracks.mockReturnValue(
        new Promise<LibraryPage>((resolve) => {
          resolveLibrary = resolve;
        }),
      );
      mockedGetQueueState.mockResolvedValue(savedWithCurrentTrack());

      await settleRestore();
      expect(useQueueStore.getState().currentTrack()?.title).toBe('Title y');

      resolveLibrary({ items: [], truncated: false });
      await settlePendingWork();

      expectNothingPlaying();
      expect(clearedPlaceholderFields()).toEqual({ stage: 'tracks' });
    });

    it('clears the placeholder when no saved track is ready to rebuild from', async () => {
      mockedGetAllTracks.mockResolvedValue({
        items: ['x', 'y'].map((id) => trackResponse(id, 'pending')),
        truncated: false,
      });

      await restore(savedWithCurrentTrack());

      expectNothingPlaying();
      expect(clearedPlaceholderFields()).toEqual({ stage: 'rebuild' });
    });

    it('keeps the rebuilt queue when the restore runs through to the native load', async () => {
      await restore(savedWithCurrentTrack());

      expect(useQueueStore.getState().tracks).toHaveLength(TWO_TRACKS);
      expect(__player.calls('add')).not.toHaveLength(0);
      expect(clearedPlaceholderFields()).toBeUndefined();
    });
  });

  describe('useQueueResume restore — a saved queue larger than one library page', () => {
    const LIBRARY_PAGE = 2000;
    const LIBRARY_SIZE = 2500;

    function libraryTracks(size: number): TrackResponse[] {
      return Array.from({ length: size }, (_, i) => trackResponse(`t${i}`));
    }

    function savedWholeLibrary(
      tracks: TrackResponse[],
      currentIndex: number,
    ): Record<string, unknown> {
      const ids = tracks.map((t) => t.id);
      return { ...validWire(), track_ids: ids, natural_order: ids, current_index: currentIndex };
    }

    function missingFromLibraryFields(): unknown {
      const call = logged.warnings.find(
        ([message]) =>
          message ===
          '[playback] saved queue tracks missing from the library read; restoring without',
      );
      return call?.[1];
    }

    it('restores every saved track when the library spans more than one page', async () => {
      const tracks = libraryTracks(LIBRARY_SIZE);
      mockedGetAllTracks.mockResolvedValue({ items: tracks, truncated: false });
      mockedGetTracks.mockResolvedValue({ items: tracks.slice(0, LIBRARY_PAGE), has_more: true });

      await restore(savedWholeLibrary(tracks, LIBRARY_SIZE - 1));

      const s = useQueueStore.getState();
      expect(s.tracks).toHaveLength(LIBRARY_SIZE);
      expect(s.currentTrack()?.title).toBe(`Title t${LIBRARY_SIZE - 1}`);
      expect(logged.warnings).toEqual([]);
    });

    it('warns with the count of saved tracks the library read did not return', async () => {
      const tracks = libraryTracks(LIBRARY_SIZE);
      const firstPage = tracks.slice(0, LIBRARY_PAGE);
      mockedGetAllTracks.mockResolvedValue({ items: firstPage, truncated: false });
      mockedGetTracks.mockResolvedValue({ items: firstPage, has_more: true });

      await restore(savedWholeLibrary(tracks, 0));

      expect(useQueueStore.getState().tracks).toHaveLength(LIBRARY_PAGE);
      expect(missingFromLibraryFields()).toEqual({
        missing: LIBRARY_SIZE - LIBRARY_PAGE,
        saved: LIBRARY_SIZE,
      });
    });
  });
});

describe('a restore whose native load fails', () => {
  beforeEach(() => {
    getQueueState.mockReset();
    saveQueueState.mockReset().mockImplementation(async () => undefined);
    fetchAudioUrls.mockReset().mockImplementation(async () => []);
  });

  function trackResponse(id: string): TrackResponse {
    return trackResponseFactory.build({
      id: asTrackId(id),
      title: `Title ${id}`,
      artist: 'Artist',
      album: null,
      duration_seconds: 200,
      added_at: '2026-01-01T00:00:00Z',
      acquisition_status: 'ready',
      artwork_url: null,
      failure_reason: null,
      year: null,
      genre: null,
      track_number: null,
      album_artist: null,
      isrc: null,
    });
  }

  const wire = {
    track_ids: ['x', 'y'],
    current_index: 1,
    position_ms: 5000,
    shuffled: false,
    repeat_mode: 'off',
    source: { kind: 'playlist', playlist_id: 'p1', name: 'Chill' },
    natural_order: ['x', 'y'],
  };

  async function restore(): Promise<void> {
    getQueueState.mockResolvedValue(wire);
    renderHook(() => useQueueResume());
    await act(async () => {
      for (let i = 0; i < LONG_FLUSH_TURNS; i++) await Promise.resolve();
    });
  }

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
    testStores().error.getState().clear();
    getAllTracks
      .mockReset()
      .mockResolvedValue({ items: ['x', 'y'].map(trackResponse), truncated: false });
    recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  describe('useQueueResume restore, saved current track unavailable', () => {
    it('resumes at 0 when the saved current track is gone from the library', async () => {
      getAllTracks.mockResolvedValue({
        items: ['x', 'z'].map((id) => trackResponse(id)),
        truncated: false,
      });
      getQueueState.mockResolvedValue({
        ...wire,
        track_ids: ['x', 'y', 'z'],
        natural_order: ['x', 'y', 'z'],
        current_index: 1,
        position_ms: 90_000,
      });
      renderHook(() => useQueueResume());
      await act(async () => {
        for (let i = 0; i < LONG_FLUSH_TURNS; i++) await Promise.resolve();
      });

      expect(useQueueStore.getState().resumePositionMs).toBe(0);
      expect(nativePlayer.seekTo).not.toHaveBeenCalled();
    });

    it('keeps the saved position when the saved current track is present', async () => {
      await restore();

      expect(useQueueStore.getState().resumePositionMs).toBe(SAVED_POSITION_MS);
      expect(nativePlayer.seekTo).toHaveBeenCalledWith(SAVED_POSITION_S);
    });
  });

  describe('useQueueResume restore, native stage failure (#2702)', () => {
    it('reports the failure against the current track when the native load rejects', async () => {
      __player.failNext('add', new Error('native add rejected'));

      await restore();

      const current = useQueueStore.getState().currentTrack();
      expect(current).not.toBeNull();
      const error = testStores().error.getState();
      expect(error.key).toBe(trackKey(current!));
      expect(error.message).toBe('native add rejected');
    });

    it('reports nothing when the native load succeeds', async () => {
      await restore();

      expect(testStores().error.getState().key).toBeNull();
    });

    it('reports nothing when the queue is replaced during the native load that then rejects', async () => {
      nativePlayer.add!.mockImplementationOnce(async () => {
        useQueueStore.getState().loadQueue([libraryTrackWithId('z')], 0, null);
        throw new Error('native add rejected late');
      });

      await restore();

      expect(useQueueStore.getState().currentTrack()).not.toBeNull();
      expect(testStores().error.getState().key).toBeNull();
    });
  });
});

describe('saving the queue state', () => {
  beforeEach(() => {
    getQueueState.mockReset();
    saveQueueState.mockReset();
    fetchAudioUrls.mockReset().mockImplementation(async () => []);
  });

  interface NativeItem {
    id: string;
  }
  const player = nativePlayer;
  const mockedSave = saveQueueState;
  const mockedFetchUrls = fetchAudioUrls;

  let nativeQueue: NativeItem[];
  let nativeIndex: number;
  let nativePosition: number;

  function modelNativePlayer(): void {
    nativeQueue = [];
    nativeIndex = -1;
    nativePosition = 0;
    player.reset!.mockImplementation(async () => {
      nativeQueue = [];
      nativeIndex = -1;
      nativePosition = 0;
    });
    player.add!.mockImplementation(async (items: NativeItem | NativeItem[]) => {
      nativeQueue = [...nativeQueue, ...(Array.isArray(items) ? items : [items])];
      if (nativeIndex < 0) nativeIndex = 0;
    });
    player.skip!.mockImplementation(async (index: number) => {
      nativeIndex = index;
      nativePosition = 0;
    });
    player.seekTo!.mockImplementation(async (seconds: number) => {
      nativePosition = seconds;
    });
    player.getActiveTrack!.mockImplementation(async () => nativeQueue[nativeIndex]);
    player.getProgress!.mockImplementation(async () => ({
      position: nativePosition,
      duration: 300,
      buffered: 300,
    }));
  }

  let app: AppStateDriver;

  function tracks(prefix: string, count: number): PlaybackTrack[] {
    return Array.from({ length: count }, (_, i) =>
      libraryTrack({ source: { kind: 'library', trackId: asTrackId(`${prefix}${i}`) } }),
    );
  }

  async function flush(): Promise<void> {
    await act(async () => {
      for (let i = 0; i < MEDIUM_FLUSH_TURNS; i++) await Promise.resolve();
    });
  }

  async function backgroundApp(): Promise<void> {
    await act(async () => {
      app.change('background');
    });
    await flush();
  }

  function deferred<T>() {
    let resolve!: (value: T) => void;
    const promise = new Promise<T>((r) => {
      resolve = r;
    });
    return { promise, resolve };
  }

  beforeEach(async () => {
    modelNativePlayer();
    app = driveAppState();
    getQueueState.mockResolvedValue({
      track_ids: [],
      current_index: 0,
      position_ms: 0,
      shuffled: false,
      repeat_mode: 'off',
      source: null,
      natural_order: [],
    });
    mockedSave.mockReset().mockResolvedValue(undefined);
    mockedFetchUrls.mockReset().mockResolvedValue([]);
    useQueueStore.getState().clearQueue();

    const a = tracks('a', THREE_TRACKS);
    useQueueStore.getState().loadQueue(a, 1, null);
    await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 1, { autoplay: false });
    nativePosition = LOADED_POSITION_S;
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  describe('useQueueResume save — a preview current track never overwrites the saved queue', () => {
    async function loadAndBackground(queue: PlaybackTrack[], index: number): Promise<void> {
      useQueueStore.getState().loadQueue(queue, index, null);
      await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), index, {
        autoplay: false,
      });
      renderHook(() => useQueueResume());
      await flush();
      await backgroundApp();
    }

    it('makes no save call for a preview-only queue', async () => {
      await loadAndBackground([previewTrack()], 0);

      expect(mockedSave).not.toHaveBeenCalled();
    });

    it('makes no save call when the current track is a preview in a library queue', async () => {
      await loadAndBackground([...tracks('a', TWO_TRACKS), previewTrack()], THIRD_ROW);

      expect(mockedSave).not.toHaveBeenCalled();
    });
  });

  describe('useQueueResume save — position and queue snapshot stay consistent', () => {
    it('saves the current queue with the native position when no load is in flight', async () => {
      renderHook(() => useQueueResume());
      await flush();

      await backgroundApp();

      expect(mockedSave).toHaveBeenCalledTimes(1);
      expect(mockedSave.mock.calls[0]![0]).toMatchObject({
        track_ids: ['a0', 'a1', 'a2'],
        current_index: 1,
        position_ms: 42_000,
      });
    });

    it('sends no save when the session ends while the snapshot is being read', async () => {
      renderHook(() => useQueueResume());
      await flush();

      const progress = deferred<{ position: number; duration: number; buffered: number }>();
      player.getProgress!.mockReturnValueOnce(progress.promise);
      await backgroundApp();
      act(() => {
        runSignOutCleanups();
      });
      progress.resolve({ position: 42, duration: 300, buffered: 300 });
      await flush();

      expect(mockedSave).not.toHaveBeenCalled();
    });

    it('never pairs a freshly started queue with the previous track position', async () => {
      renderHook(() => useQueueResume());
      await flush();

      const urls = deferred<ResolvedAudioUrl[]>();
      mockedFetchUrls.mockReturnValueOnce(urls.promise);
      const b = tracks('b', FOUR_TRACKS);
      useQueueStore.getState().loadQueue(b, THIRD_ROW, null);
      const load = loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), THIRD_ROW, {
        autoplay: false,
      });

      await backgroundApp();
      await backgroundApp();

      for (const [body] of mockedSave.mock.calls) {
        expect(body).not.toMatchObject({
          track_ids: ['b0', 'b1', 'b2', 'b3'],
          position_ms: 42_000,
        });
      }
      expect(mockedSave).not.toHaveBeenCalled();

      urls.resolve([]);
      await act(async () => {
        await load;
      });
      nativePosition = EARLY_POSITION_S;

      await backgroundApp();

      expect(mockedSave).toHaveBeenCalledTimes(1);
      expect(mockedSave.mock.calls[0]![0]).toMatchObject({
        track_ids: ['b0', 'b1', 'b2', 'b3'],
        current_index: 2,
        position_ms: 7_000,
      });
    });

    it('waits out a native load op instead of reading between its add and its seek', async () => {
      renderHook(() => useQueueResume());
      await flush();

      const added = deferred<void>();
      const b = tracks('b', TWO_TRACKS);
      useQueueStore.getState().loadQueue(b, 0, null);
      const addImpl = player.add!.getMockImplementation()!;
      player.add!.mockImplementationOnce(async (items: NativeItem[]) => {
        await addImpl(items);
        await added.promise;
      });
      const load = loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, {
        autoplay: false,
        startPositionMs: 30_000,
      });
      await flush();
      expect(nativeQueue.map((t) => t.id)).toEqual(['library:b0', 'library:b1']);

      await backgroundApp();
      added.resolve();
      await act(async () => {
        await load;
      });
      await flush();

      expect(mockedSave).toHaveBeenCalledTimes(1);
      expect(mockedSave.mock.calls[0]![0]).toMatchObject({
        track_ids: ['b0', 'b1'],
        current_index: 0,
        position_ms: 30_000,
      });
    });

    it('skips a save while the native player has not yet caught up with a store skip', async () => {
      renderHook(() => useQueueResume());
      await flush();

      useQueueStore.getState().syncCurrentIndex(THIRD_ROW);

      await backgroundApp();

      expect(mockedSave).not.toHaveBeenCalled();
    });
  });

  describe('useQueueResume save — concurrent triggers land in snapshot order', () => {
    let server: Pick<WireSchemas['QueueStateResponse'], 'position_ms'> | null;
    let inFlight: number;
    let maxInFlight: number;
    let pendingPuts: { resolve: () => void }[];

    function modelServer(): void {
      server = null;
      inFlight = 0;
      maxInFlight = 0;
      pendingPuts = [];
      mockedSave.mockImplementation((body) => {
        inFlight += 1;
        maxInFlight = Math.max(maxInFlight, inFlight);
        const put = deferred<void>();
        pendingPuts.push({ resolve: () => put.resolve() });
        return put.promise.then(() => {
          inFlight -= 1;
          server = { position_ms: body.position_ms };
        });
      });
    }

    beforeEach(() => {
      jest.useFakeTimers();
      modelServer();
    });

    afterEach(() => {
      jest.useRealTimers();
    });

    it('keeps the later snapshot on the server when the older PUT resolves last', async () => {
      renderHook(() => useQueueResume());
      await flush();

      await act(async () => {
        jest.advanceTimersByTime(SAVE_INTERVAL_MS);
      });
      await flush();
      expect(pendingPuts).toHaveLength(1);

      nativePosition = SECOND_POSITION_S;
      await backgroundApp();
      for (const put of pendingPuts.slice(1)) put.resolve();
      await flush();
      pendingPuts[0]!.resolve();
      await flush();
      for (const put of pendingPuts.slice(1)) put.resolve();
      await flush();

      expect(server).toEqual({ position_ms: SECOND_POSITION_S * MS_PER_SECOND });
      expect(maxInFlight).toBe(1);
    });

    it('coalesces triggers that arrive during one in-flight save into one follow-up save', async () => {
      renderHook(() => useQueueResume());
      await flush();

      await backgroundApp();
      nativePosition = THIRD_POSITION_S;
      await backgroundApp();
      await backgroundApp();
      await act(async () => {
        jest.advanceTimersByTime(SAVE_INTERVAL_MS);
      });
      await flush();
      expect(pendingPuts).toHaveLength(1);

      pendingPuts[0]!.resolve();
      await flush();
      expect(pendingPuts).toHaveLength(TWO_PUTS);
      pendingPuts[1]!.resolve();
      await flush();

      expect(mockedSave.mock.calls.map(([body]) => body.position_ms)).toEqual([
        LOADED_POSITION_S * MS_PER_SECOND,
        THIRD_POSITION_S * MS_PER_SECOND,
      ]);
      expect(server).toEqual({ position_ms: THIRD_POSITION_S * MS_PER_SECOND });
    });

    it('logs the rejection the save PUT threw', async () => {
      renderHook(() => useQueueResume());
      await flush();
      const logged = recordLogs();
      const networkDown = new Error('network down');
      mockedSave.mockRejectedValueOnce(networkDown);

      await backgroundApp();

      expect(logged.warnings).toContainEqual([
        '[playback] failed to save queue state',
        {
          error: { kind: 'unknown', message: 'network down' },
        },
      ]);
    });

    it('saves again after a failed save instead of wedging the guard', async () => {
      renderHook(() => useQueueResume());
      await flush();
      recordLogs();
      mockedSave.mockRejectedValueOnce(new Error('network down'));

      await backgroundApp();

      nativePosition = FOURTH_POSITION_S;
      await backgroundApp();
      pendingPuts[0]!.resolve();
      await flush();

      expect(server).toEqual({ position_ms: 70_000 });
    });
  });

  describe('useQueueResume — duplicate track ids round-trip to the playing copy', () => {
    function trackResponse(id: string): TrackResponse {
      return trackResponseFactory.build({
        id: asTrackId(id),
        title: id,
        artist: 'Artist',
        album: null,
        duration_seconds: 300,
        added_at: '2026-01-01T00:00:00Z',
        acquisition_status: 'ready',
        artwork_url: null,
        failure_reason: null,
        year: null,
        genre: null,
        track_number: null,
        album_artist: null,
        isrc: null,
      });
    }

    function queueOf(...ids: string[]): PlaybackTrack[] {
      return ids.map((id) => libraryTrack({ source: { kind: 'library', trackId: asTrackId(id) } }));
    }

    async function saveWhilePlaying(
      startIndex: number,
      shuffled: boolean,
    ): Promise<SaveQueueStateRequest> {
      useQueueStore.getState().clearQueue();
      useQueueStore.getState().loadQueue(queueOf('x', 'y', 'x', 'z'), startIndex, null);
      if (shuffled) {
        useQueueStore.setState({ playOrder: [THIRD_ROW, 1, FOURTH_ROW, 0], shuffled: true });
      }
      await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), startIndex, {
        autoplay: false,
      });
      nativePosition = SHUFFLE_POSITION_S;

      const { unmount } = renderHook(() => useQueueResume());
      await flush();
      await backgroundApp();
      unmount();
      expect(mockedSave).toHaveBeenCalledTimes(1);
      return mockedSave.mock.calls[0]![0];
    }

    async function restore(body: QueueStateResponse): Promise<void> {
      useQueueStore.getState().clearQueue();
      modelNativePlayer();
      getQueueState.mockResolvedValue(body);
      getAllTracks.mockResolvedValue({
        items: ['x', 'y', 'z'].map(trackResponse),
        truncated: false,
      });
      renderHook(() => useQueueResume());
      await flush();
      await flush();
    }

    function playingCopy(): PlayingCopy {
      const s = useQueueStore.getState();
      return {
        index: s.currentIndex,
        ids: orderedQueueTracks(s).map((t) =>
          t.source.kind === 'library' ? t.source.trackId : '',
        ),
      };
    }

    it.each([
      ['natural order', false, (b: SaveQueueStateRequest) => b],
      ['play order alone', false, (b: SaveQueueStateRequest) => ({ ...b, natural_order: [] })],
      ['shuffled natural order', true, (b: SaveQueueStateRequest) => b],
    ])(
      'saves and restores the second copy of a duplicated track when it is playing (%s)',
      async (_label, shuffled, wire) => {
        const startIndex = shuffled ? FOURTH_ROW : THIRD_ROW;
        const body = await saveWhilePlaying(startIndex, shuffled);

        expect(body.current_index).toBe(startIndex);
        expect(body.track_ids[body.current_index]).toBe('x');

        await restore(queueStateAsServed(wire(body)));

        const restored = playingCopy();
        expect(restored.ids).toEqual(body.track_ids);
        expect(restored.index).toBe(startIndex);
        expect(nativeIndex).toBe(startIndex);
        expect(nativePosition).toBe(SHUFFLE_POSITION_S);
      },
    );
  });

  describe('useQueueResume save — skips unchanged state and stays within the server cap', () => {
    it('sends one save for two ticks when nothing changed', async () => {
      renderHook(() => useQueueResume());
      await flush();

      await backgroundApp();
      await backgroundApp();

      expect(mockedSave).toHaveBeenCalledTimes(1);
    });

    it.each([
      ['position', () => void (nativePosition = SECOND_POSITION_S)],
      [
        'index',
        () => {
          useQueueStore.getState().skipToIndex(THIRD_ROW);
          nativeIndex = THIRD_ROW;
        },
      ],
      ['shuffle', () => useQueueStore.getState().toggleShuffle()],
      ['repeat', () => useQueueStore.getState().setRepeatMode('one')],
    ])('saves again after the %s changes', async (_name, change) => {
      renderHook(() => useQueueResume());
      await flush();
      await backgroundApp();

      act(() => {
        change();
      });
      await backgroundApp();

      expect(mockedSave).toHaveBeenCalledTimes(TWO_SAVES);
    });

    it('retries an unchanged queue after a failed save', async () => {
      mockedSave.mockRejectedValueOnce(new Error('boom'));
      renderHook(() => useQueueResume());
      await flush();

      await backgroundApp();
      await backgroundApp();

      expect(mockedSave).toHaveBeenCalledTimes(TWO_SAVES);
    });

    it.each([0, MIDDLE_INDEX, LAST_INDEX])(
      'caps a 12000-track queue at 10000 ids per list with the current track at %i',
      async (index) => {
        const big = tracks('t', HUGE_QUEUE_LENGTH);
        useQueueStore.getState().clearQueue();
        useQueueStore.getState().loadQueue(big, index, null);
        await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), index, {
          autoplay: false,
        });
        renderHook(() => useQueueResume());
        await flush();

        await backgroundApp();

        const body = mockedSave.mock.calls[0]![0];
        expect(body.track_ids.length).toBeLessThanOrEqual(SAVED_IDS_CAP);
        expect(body.natural_order.length).toBeLessThanOrEqual(SAVED_IDS_CAP);
        expect(body.track_ids[body.current_index]).toBe(`t${index}`);
        expect([...body.natural_order].sort()).toEqual([...body.track_ids].sort());
      },
    );
  });
});

describe('a save issued while another drains', () => {
  beforeEach(() => {
    getQueueState.mockReset().mockImplementation(async () => null);
    saveQueueState.mockReset();
    fetchAudioUrls.mockReset().mockImplementation(async () => []);
  });

  const player = nativePlayer;
  const mockedSave = saveQueueState;

  describe('useQueueResume save — a save issued as the drain finishes is not dropped', () => {
    it.each(Array.from({ length: 30 }, (_, offset) => offset))(
      'saves the latest position when the second trigger lands %i ticks after the first',
      async (offset) => {
        let position = 1;
        const app = driveAppState();
        player.getActiveTrack!.mockImplementation(async () => ({ id: 'library:a0' }));
        player.getProgress!.mockImplementation(async () => ({
          position,
          duration: 300,
          buffered: 0,
        }));
        mockedSave.mockReset().mockResolvedValue(undefined);
        const tracks = [libraryTrack({ source: { kind: 'library', trackId: asTrackId('a0') } })];
        useQueueStore.getState().clearQueue();
        useQueueStore.getState().loadQueue(tracks, 0, null);
        await loadNativeQueue(orderedQueueTracks(useQueueStore.getState()), 0, { autoplay: false });
        renderHook(() => useQueueResume());
        await act(async () => {
          for (let i = 0; i < MEDIUM_FLUSH_TURNS; i++) await Promise.resolve();
        });

        await act(async () => {
          app.change('background');
          for (let tick = 0; tick < offset; tick++) await Promise.resolve();
          position = LATE_POSITION_S;
          app.change('background');
          for (let i = 0; i < LONGEST_FLUSH_TURNS; i++) await Promise.resolve();
        });

        const last = mockedSave.mock.calls.at(-1)![0];
        expect(last.position_ms).toBe(LATE_POSITION_S * MS_PER_SECOND);
      },
    );
  });
});

describe('restoring a saved queue when the library read hit its cap', () => {
  const saved = {
    track_ids: ['x', 'past-cap'],
    current_index: 0,
    position_ms: 5000,
    shuffled: false,
    repeat_mode: 'off',
    source: { kind: 'playlist', playlist_id: 'p1', name: 'Chill' },
    natural_order: ['x', 'past-cap'],
  };
  let capLogs: RecordedLogs;

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
    getQueueState.mockReset().mockResolvedValue(saved);
    getAllTracks.mockReset().mockResolvedValue({
      items: [trackResponseFactory.build({ id: asTrackId('x') })],
      truncated: true,
    });
    capLogs = recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('does not rebuild a queue that silently lacks a saved track past the cap', async () => {
    renderHook(() => useQueueResume());
    await act(async () => {
      for (let i = 0; i < LONG_FLUSH_TURNS; i++) await Promise.resolve();
    });

    expect(useQueueStore.getState().tracks).toHaveLength(0);
    expect(capLogs.warnings).toContainEqual([expect.stringContaining('hit its cap')]);
  });
});

describe('queue save and restore failures move playback_health counters', () => {
  const wire = {
    track_ids: ['x', 'y'],
    current_index: 1,
    position_ms: 5000,
    shuffled: false,
    repeat_mode: 'off',
    source: { kind: 'playlist', playlist_id: 'p1', name: 'Chill' },
    natural_order: ['x', 'y'],
  };

  function readyTrack(id: string): TrackResponse {
    return trackResponseFactory.build({
      id: asTrackId(id),
      title: id,
      artist: 'A',
      acquisition_status: 'ready',
    });
  }

  async function settle(): Promise<void> {
    await act(async () => {
      for (let i = 0; i < LONG_FLUSH_TURNS; i++) await Promise.resolve();
    });
  }

  async function flushedPayloads(): Promise<Record<string, unknown>[]> {
    flushPlaybackHealth();
    const events = await sentEvents();
    return events.map((event) => {
      const counts = { ...event.payload };
      delete counts.session_id;
      return counts;
    });
  }

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
    getQueueState.mockReset().mockResolvedValue(wire);
    saveQueueState.mockReset().mockResolvedValue(undefined);
    getAllTracks
      .mockReset()
      .mockResolvedValue({ items: ['x', 'y'].map(readyTrack), truncated: false });
    recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('counts a rejected save', async () => {
    const app = driveAppState();
    const queue = [libraryTrack(), libraryTrack()];
    useQueueStore.getState().loadQueue(queue, 0, null);
    nativePlayer.getActiveTrack!.mockResolvedValue({ id: trackKey(queue[0]!) });
    getQueueState.mockResolvedValue({ ...wire, track_ids: [], natural_order: [] });
    saveQueueState.mockRejectedValue(new Error('boom'));

    renderHook(() => useQueueResume());
    await settle();
    await act(async () => {
      app.change('background');
    });
    await settle();

    expect(saveQueueState).toHaveBeenCalledTimes(1);
    expect(await flushedPayloads()).toEqual([expect.objectContaining({ queue_save_failed: 1 })]);
  });

  it('counts a failed state fetch as a fetch-stage restore failure', async () => {
    getQueueState.mockRejectedValue(new Error('down'));
    renderHook(() => useQueueResume());
    await settle();

    expect(await flushedPayloads()).toEqual([
      expect.objectContaining({ queue_restore_failed_fetch: 1, queue_state_rejected: 0 }),
    ]);
  });

  it('counts a failed library read as a tracks-stage restore failure', async () => {
    getAllTracks.mockRejectedValue(new Error('down'));
    renderHook(() => useQueueResume());
    await settle();

    expect(await flushedPayloads()).toEqual([
      expect.objectContaining({ queue_restore_failed_tracks: 1 }),
    ]);
  });

  it('counts a failed native load as a native-stage restore failure', async () => {
    nativePlayer.add!.mockRejectedValue(new Error('native'));
    renderHook(() => useQueueResume());
    await settle();

    expect(await flushedPayloads()).toEqual([
      expect.objectContaining({ queue_restore_failed_native: 1 }),
    ]);
  });

  it('counts a malformed saved state as rejected, not as a restore failure', async () => {
    getQueueState.mockResolvedValue({ ...wire, track_ids: 'x,y' });
    renderHook(() => useQueueResume());
    await settle();

    expect(await flushedPayloads()).toEqual([
      expect.objectContaining({ queue_state_rejected: 1, queue_restore_failed_fetch: 0 }),
    ]);
  });
});

describe('a queue save the server rejects as a client fault', () => {
  const BAD_REQUEST = 400;
  const SERVICE_UNAVAILABLE = 503;
  const SETTLE_TICKS = 40;
  const SAVE_ATTEMPTS = 3;
  let app: AppStateDriver;

  async function settle(): Promise<void> {
    await act(async () => {
      for (let i = 0; i < SETTLE_TICKS; i++) await Promise.resolve();
    });
  }

  async function backgroundApp(): Promise<void> {
    await act(async () => {
      app.change('background');
    });
    await settle();
  }

  async function reportedMessages(): Promise<string[]> {
    return (await sentEvents())
      .filter((event) => event.type === 'client_error')
      .map((event) => String(event.payload.message));
  }

  async function saveRejectedWith(error: Error): Promise<void> {
    saveQueueState.mockRejectedValue(error);
    renderHook(() => useQueueResume());
    await settle();
    await backgroundApp();
  }

  beforeEach(() => {
    app = driveAppState();
    recordLogs();
    getQueueState.mockReset().mockResolvedValue({
      track_ids: [],
      current_index: 0,
      position_ms: 0,
      shuffled: false,
      repeat_mode: 'off',
      source: null,
      natural_order: [],
    });
    saveQueueState.mockReset();
    const queue = [libraryTrack(), libraryTrack()];
    useQueueStore.getState().loadQueue(queue, 0, null);
    nativePlayer.getActiveTrack!.mockResolvedValue({ id: trackKey(queue[0]!) });
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('reports a 400 with the server error code', async () => {
    await saveRejectedWith(new ApiError(BAD_REQUEST, 'bad', 'playback.malformed_track_id'));

    expect(await reportedMessages()).toEqual([
      expect.stringContaining('playback.malformed_track_id'),
    ]);
  });

  it('reports the same queue fingerprint once however often the save retries', async () => {
    await saveRejectedWith(new ApiError(BAD_REQUEST, 'bad', 'playback.malformed_track_id'));
    await backgroundApp();
    await backgroundApp();

    expect(saveQueueState).toHaveBeenCalledTimes(SAVE_ATTEMPTS);
    expect(await reportedMessages()).toHaveLength(1);
  });

  it('reports again once the queue changes', async () => {
    await saveRejectedWith(new ApiError(BAD_REQUEST, 'bad', 'playback.natural_order_mismatch'));
    saveQueueState.mockRejectedValue(
      new ApiError(BAD_REQUEST, 'bad', 'playback.malformed_track_id'),
    );
    useQueueStore.getState().loadQueue([libraryTrack(), libraryTrack(), libraryTrack()], 0, null);
    nativePlayer.getActiveTrack!.mockResolvedValue({
      id: trackKey(useQueueStore.getState().currentTrack()!),
    });
    await backgroundApp();

    expect(await reportedMessages()).toEqual([
      expect.stringContaining('playback.natural_order_mismatch'),
      expect.stringContaining('playback.malformed_track_id'),
    ]);
  });

  it('does not report a 5xx', async () => {
    await saveRejectedWith(new ApiError(SERVICE_UNAVAILABLE, 'down', 'playback.unavailable'));

    expect(saveQueueState).toHaveBeenCalledTimes(1);
    expect(await reportedMessages()).toEqual([]);
  });

  it('does not report a network failure', async () => {
    await saveRejectedWith(new NetworkError('transport', 'offline'));

    expect(saveQueueState).toHaveBeenCalledTimes(1);
    expect(await reportedMessages()).toEqual([]);
  });

  it('does not report an expired session', async () => {
    const unauthorized = 401;
    await saveRejectedWith(new ApiError(unauthorized, 'expired', 'auth.token_expired'));

    expect(saveQueueState).toHaveBeenCalledTimes(1);
    expect(await reportedMessages()).toEqual([]);
  });

  it('does not report throttling', async () => {
    const tooManyRequests = 429;
    await saveRejectedWith(new ApiError(tooManyRequests, 'slow down', 'playback.rate_limited'));

    expect(saveQueueState).toHaveBeenCalledTimes(1);
    expect(await reportedMessages()).toEqual([]);
  });
});

describe('resuming through a memory playback port', () => {
  const NOW = '2026-01-01T00:00:00Z';

  function libraryRow(id: string): TrackResponse {
    return trackResponseFactory.build({
      id: asTrackId(id),
      title: `Title ${id}`,
      artist: 'Artist',
      album: null,
      duration_seconds: 200,
      added_at: NOW,
      acquisition_status: 'ready',
      artwork_url: null,
      failure_reason: null,
      year: null,
      genre: null,
      track_number: null,
      album_artist: null,
      isrc: null,
    });
  }

  function queueState(ids: string[]): QueueToSave {
    return {
      trackIds: ids.map(asTrackId),
      naturalOrder: ids.map(asTrackId),
      currentIndex: 0,
      positionMs: 1000,
      shuffled: false,
      repeatMode: 'off',
      source: null,
    };
  }

  let restoredIds: () => string[];

  function useMemoryPort(seed: Parameters<typeof createMemoryPlaybackPort>[0]) {
    currentPort = createMemoryPlaybackPort(seed);
    session = createTestSession(currentPort);
    return currentPort;
  }

  async function settle(): Promise<void> {
    await act(async () => {
      for (let i = 0; i < LONG_FLUSH_TURNS; i++) await Promise.resolve();
    });
  }

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
    recordLogs();
    restoredIds = () => orderedQueueTracks(useQueueStore.getState()).map((t) => trackKey(t));
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('restores nothing from an empty queue state', async () => {
    useMemoryPort({ tracks: [libraryRow('a')], queueState: queueState([]) });
    renderHook(() => useQueueResume());
    await settle();
    expect(useQueueStore.getState().tracks).toHaveLength(0);
  });

  it('restores the seeded tracks in order', async () => {
    useMemoryPort({
      tracks: ['a', 'b', 'c'].map(libraryRow),
      queueState: queueState(['c', 'a', 'b']),
    });
    renderHook(() => useQueueResume());
    await settle();
    expect(restoredIds()).toEqual(['library:c', 'library:a', 'library:b']);
  });

  it('returns a queue state saved after a change from the next read', async () => {
    const port = useMemoryPort({ tracks: [libraryRow('a')], queueState: queueState([]) });
    const saved = queueState(['a']);
    await port.saveQueueState(saved);
    expect(await port.getQueueState()).toEqual({ ok: true, value: saved });
  });

  it('does not restore a saved track the library no longer has', async () => {
    useMemoryPort({
      tracks: ['a', 'c'].map(libraryRow),
      queueState: queueState(['a', 'gone', 'c']),
    });
    renderHook(() => useQueueResume());
    await settle();
    expect(restoredIds()).not.toContain('library:gone');
  });
});
