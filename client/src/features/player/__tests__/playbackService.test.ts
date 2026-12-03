import { testQueue as useQueueStore } from '@testing/fakes/queue/testQueue';
import { fileSystemDouble as __fs } from '@testing/fakes/files/expoFileSystemDouble';
import { Event, type RemoteDuckEvent } from 'react-native-track-player';
import { trackPlayerMocks } from '@testing/fakes/trackPlayerDouble';
import { fieldOf, unvalidatedTrackId } from '@testing/typedDoubles';

import { asTrackId, asUserId, type TrackId, trackKey, type PlaybackTrack } from '@shared/catalog';
import { notifyIdentityChange } from '@shared/session';

import { redactPlaybackErrorMessage } from '@features/player/core/errors';
import {
  resetPlaybackForSignOut as resetPlaybackForSignOutOn,
  createPlaybackService,
} from '@features/player/adapters/native/playbackService';
import {
  audioReplacements,
  createAudioReplacements,
  createTestPlaybackService,
  createTestSession,
  createMemoryPlaybackPort,
  testStores,
} from '@features/player/__tests__/fakes';
import { createPlaybackHttp } from '@features/player/adapters/http/playbackHttp';
import { prefetchNext as prefetchNextOn } from '@features/player/adapters/native/audioPrefetch';
import type { NativeSession } from '@features/player/adapters/native/nativeSession';
import type { QueueStoreAccess } from '@features/player/core/queueTypes';
import type { WidgetBridge } from '@features/player/ports/ports';
import {
  previewTrack,
  libraryTrackWithId,
  cdnAudioUrls,
} from '@features/player/__tests__/fixtures';
import { signInTestUser } from '@testing/signInTestUser';
import { freezeDate, type FrozenDate } from '@testing/freezeDate';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';
const RESTART_THRESHOLD_MS = 3_000;
const QUEUE_OUT_OF_SYNC_MESSAGE = 'The queue fell out of sync. Tap retry to reload it.';
const QUEUE_UPDATE_FAILED_MESSAGE = "Couldn't update the queue. Tap retry to resync.";
const MAX_TRACKED_RECOVERIES = 64;
const RECOVERY_ATTEMPTS_PER_TRACK = 2;
const SIGNED_URL_PATTERN = /deadbeef|X-Amz-Signature/;
const RECOVERY_COOLDOWN_BASE_MS = 30_000;

let session: NativeSession;

beforeEach(async () => {
  await signInTestUser();
  session = createTestSession(createPlaybackHttp({ pinnedUri: () => undefined }));
});

function playbackService(): Promise<void> {
  return createTestPlaybackService(session)();
}

function resetPlaybackForSignOut(queue: QueueStoreAccess): Promise<void> {
  return resetPlaybackForSignOutOn(session, queue);
}

function prefetchNext(queue: QueueStoreAccess, activeIndex: number): Promise<void> {
  return prefetchNextOn(session, queue, activeIndex);
}

function wasSwappedToLocal(trackId: TrackId): boolean {
  return session.swaps.has(trackId);
}

const { __player } = jest.requireMock('react-native-track-player');
const { __http } = require('@testing/doubles/fetch.js');

describe('the audio cache invalidator the service registers', () => {
  const CACHE_DIR_URI = 'file:///cache/audio-prefetch';

  function cachedNames(): string[] {
    return Object.keys(__fs.allFiles())
      .map((uri) => uri.slice(CACHE_DIR_URI.length + 1))
      .sort();
  }

  beforeEach(async () => {
    await playbackService();
  });

  describe('playbackService — the registered audio cache invalidator', () => {
    it('evicts every cached file of a track whose id has the branded shape', () => {
      __fs.seedFile(`${CACHE_DIR_URI}/t1.v1.mp3`, 'a');
      __fs.seedFile(`${CACHE_DIR_URI}/t1.v2.mp3`, 'b');
      __fs.seedFile(`${CACHE_DIR_URI}/t2.v1.mp3`, 'c');

      audioReplacements.replaced(asTrackId('t1'));

      expect(cachedNames()).toEqual(['t2.v1.mp3']);
    });

    it('leaves the cache untouched for an id the brand rejects', () => {
      __fs.seedFile(`${CACHE_DIR_URI}/t1.v1.mp3`, 'a');

      audioReplacements.replaced(unvalidatedTrackId('../../t1'));

      expect(cachedNames()).toEqual(['t1.v1.mp3']);
    });
  });
});

describe('native PlaybackError handling', () => {
  type PlaybackErrorHandler = (data: { code: string; message: string }) => void;

  async function playbackErrorHandler(): Promise<PlaybackErrorHandler> {
    await playbackService();
    const registration = __player
      .calls('addEventListener')
      .find(([event]: [unknown]) => event === Event.PlaybackError);
    if (!registration) throw new Error('no PlaybackError listener was registered');
    return registration[1];
  }

  afterEach(() => {
    testStores().error.getState().clear();
    useQueueStore.getState().clearQueue();
  });

  describe('playbackService — a native PlaybackError never stores a signed URL or token', () => {
    it('reports the failing track with the tokenized stream URL redacted', async () => {
      const track = previewTrack();
      useQueueStore.getState().loadQueue([track], 0, null);
      const handler = await playbackErrorHandler();
      const streamUrl =
        'https://audio.altune.example/stream/trk-1?X-Amz-Signature=deadbeef&token=s3cr3t-token';

      handler({
        code: 'android-io-bad-http-status',
        message: `Response code: 403 url=${streamUrl}`,
      });

      await flushPromises();
      const stored = testStores().error.getState();
      expect(stored.key).toBe('preview:https://cdn.example/p.mp3');
      expect(stored.message).not.toMatch(/s3cr3t-token|deadbeef|audio\.altune\.example/);
      expect(stored.message).toBe('Response code: 403 url=[redacted url]');
    });
  });

  describe('playbackService — a native PlaybackError is stored with a typed failure kind', () => {
    async function kindFor(
      code: string | undefined,
      message: string | undefined,
    ): Promise<unknown> {
      const track = previewTrack();
      useQueueStore.getState().loadQueue([track], 0, null);
      const handler = await playbackErrorHandler();

      const nativeEvent: Parameters<typeof handler>[0] = JSON.parse(
        JSON.stringify({ code, message }),
      );
      handler(nativeEvent);

      await flushPromises();
      expect(testStores().error.getState().key).toBe('preview:https://cdn.example/p.mp3');
      return testStores().error.getState().kind;
    }

    it('tells a lost connection apart from an undecodable file', async () => {
      const network = await kindFor('android-io-network-connection-failed', 'Source error');
      const decode = await kindFor('android-decoding-failed', 'Source error');

      expect(network).toBe('network');
      expect(decode).toBe('decode');
    });

    it('classifies a refused (403) stream request as auth and a 404 as not found', async () => {
      expect(await kindFor('android-io-bad-http-status', 'Response code: 403')).toBe('auth');
      expect(await kindFor('android-io-bad-http-status', 'Response code: 404')).toBe('not_found');
    });

    it('stores unknown when the native event carries no code or message', async () => {
      const kind = await kindFor(undefined, undefined);

      expect(kind).toBe('unknown');
      expect(testStores().error.getState().message).toBe('Playback failed');
    });
  });

  describe('playbackService — an unmapped native PlaybackError code is logged', () => {
    let recorded: RecordedLogs;

    beforeEach(() => {
      recorded = recordLogs();
    });

    async function fire(code: string, message: string): Promise<PlaybackTrack> {
      const track = previewTrack();
      useQueueStore.getState().loadQueue([track], 0, null);
      const handler = await playbackErrorHandler();
      const nativeEvent: Parameters<typeof handler>[0] = JSON.parse(
        JSON.stringify({ code, message }),
      );
      handler(nativeEvent);
      await flushPromises();
      return track;
    }

    it('warns once with the code and track key, and keeps the unknown kind', async () => {
      const track = await fire('android-audio-track-init-failed', 'AudioTrack init failed');

      const ours = recorded.warnings.filter(
        ([, detail]) => fieldOf(detail, 'trackKey') === redactPlaybackErrorMessage(trackKey(track)),
      );
      expect(ours).toHaveLength(1);
      expect(ours[0]?.[1]).toEqual({
        code: 'android-audio-track-init-failed',
        trackKey: redactPlaybackErrorMessage(trackKey(track)),
        error: 'AudioTrack init failed',
      });
      expect(testStores().error.getState().kind).toBe('unknown');
    });

    it('warns for the unmapped code only and leaves a mapped code on its kind', async () => {
      await fire('android-audio-track-init-failed', 'AudioTrack init failed');
      await fire('android-io-network-connection-failed', 'Source error');

      const warnedCodes = recorded.warnings.map(([, detail]) => fieldOf(detail, 'code'));
      expect(warnedCodes).toContain('android-audio-track-init-failed');
      expect(warnedCodes).not.toContain('android-io-network-connection-failed');
      expect(testStores().error.getState().kind).toBe('network');
    });
  });

  describe('playbackService — recovery is budgeted per track', () => {
    const RECOVER_TRACK_1 = 'POST /v1/tracks/trk-1/audio/recover';
    const RECOVER_TRACK_2 = 'POST /v1/tracks/trk-2/audio/recover';
    const MANY_ERRORS = RECOVERY_ATTEMPTS_PER_TRACK + 6;

    let clock: FrozenDate;

    async function failPlaybackOnce(onError: PlaybackErrorHandler): Promise<void> {
      onError({ code: 'android-io-bad-http-status', message: 'Response code: 403' });
      await flushPromises();
    }

    async function failPlayback(times: number): Promise<PlaybackErrorHandler> {
      const onError = await playbackErrorHandler();
      for (let i = 0; i < times; i += 1) await failPlaybackOnce(onError);
      return onError;
    }

    beforeEach(() => {
      clock = freezeDate(Date.parse('2026-09-19T10:00:00Z'));
      __http.replyAll({ status: 204 });
      useQueueStore.getState().loadQueue([libraryTrackWithId('trk-1')], 0, null);
    });

    afterEach(async () => {
      jest.useRealTimers();
      await resetPlaybackForSignOut(useQueueStore);
    });

    it('asks the server to recover the track the first time it fails', async () => {
      await failPlayback(1);

      expect(__http.countFor(RECOVER_TRACK_1)).toBe(1);
    });

    it('stops asking once the track has spent its budget, however many errors arrive', async () => {
      await failPlayback(MANY_ERRORS);

      expect(__http.countFor(RECOVER_TRACK_1)).toBe(RECOVERY_ATTEMPTS_PER_TRACK);
    });

    it('still reports every failure to the user once the budget is spent', async () => {
      const onError = await failPlayback(MANY_ERRORS);

      onError({ code: 'android-decoding-failed', message: 'Source error' });

      await flushPromises();
      expect(testStores().error.getState().kind).toBe('decode');
    });

    it('keeps refusing while the track is still cooling down', async () => {
      const onError = await failPlayback(RECOVERY_ATTEMPTS_PER_TRACK);

      clock.advance(RECOVERY_COOLDOWN_BASE_MS - 1);
      await failPlaybackOnce(onError);

      expect(__http.countFor(RECOVER_TRACK_1)).toBe(RECOVERY_ATTEMPTS_PER_TRACK);
    });

    it('gives the track one more attempt once its cooldown has passed', async () => {
      const onError = await failPlayback(RECOVERY_ATTEMPTS_PER_TRACK);

      clock.advance(RECOVERY_COOLDOWN_BASE_MS);
      await failPlaybackOnce(onError);

      expect(__http.countFor(RECOVER_TRACK_1)).toBe(RECOVERY_ATTEMPTS_PER_TRACK + 1);
    });

    it('doubles the cooldown each time a track spends another attempt', async () => {
      const onError = await failPlayback(RECOVERY_ATTEMPTS_PER_TRACK);
      clock.advance(RECOVERY_COOLDOWN_BASE_MS);
      await failPlaybackOnce(onError);

      clock.advance(RECOVERY_COOLDOWN_BASE_MS);
      await failPlaybackOnce(onError);

      expect(__http.countFor(RECOVER_TRACK_1)).toBe(RECOVERY_ATTEMPTS_PER_TRACK + 1);
    });

    it('holds a budget per track, so one failing track cannot silence another', async () => {
      await failPlayback(MANY_ERRORS);

      useQueueStore.getState().loadQueue([libraryTrackWithId('trk-2')], 0, null);
      await failPlayback(1);

      expect(__http.countFor(RECOVER_TRACK_2)).toBe(1);
    });

    it('refuses a new track once it is already tracking a queue-full of failing ones', async () => {
      const onError = await playbackErrorHandler();
      for (let i = 0; i < MAX_TRACKED_RECOVERIES; i += 1) {
        useQueueStore.getState().loadQueue([libraryTrackWithId(`trk-f${i}`)], 0, null);
        await failPlaybackOnce(onError);
      }

      useQueueStore.getState().loadQueue([libraryTrackWithId('trk-2')], 0, null);
      await failPlaybackOnce(onError);

      expect(__http.countFor(RECOVER_TRACK_2)).toBe(0);
    });

    it('gives the next user a fresh budget after a sign-out', async () => {
      await failPlayback(MANY_ERRORS);

      await resetPlaybackForSignOut(useQueueStore);
      useQueueStore.getState().loadQueue([libraryTrackWithId('trk-1')], 0, null);
      await failPlayback(1);

      expect(__http.countFor(RECOVER_TRACK_1)).toBe(RECOVERY_ATTEMPTS_PER_TRACK + 1);
    });
  });
});

describe('RemoteDuck interruption handling', () => {
  async function remoteDuckHandler(): Promise<(data: RemoteDuckEvent) => void> {
    await playbackService();
    const registration = __player
      .calls('addEventListener')
      .find(([event]: [unknown]) => event === Event.RemoteDuck);
    if (!registration) throw new Error('no RemoteDuck listener was registered');
    return registration[1];
  }

  describe('playbackService — RemoteDuck resumes playback after an interruption', () => {
    beforeEach(() => {
      notifyIdentityChange(asUserId('user-1'));
    });

    it('does not resume when no user is signed in (#827)', async () => {
      const handler = await remoteDuckHandler();
      notifyIdentityChange(null);

      handler({ paused: false, permanent: false });

      expect(__player.calls('play')).toHaveLength(0);
    });

    it('registers a RemoteDuck listener', async () => {
      const handler = await remoteDuckHandler();

      expect(typeof handler).toBe('function');
    });

    it('resumes playback when a non-permanent interruption ends', async () => {
      const handler = await remoteDuckHandler();

      handler({ paused: false, permanent: false });

      expect(__player.calls('play')).toHaveLength(1);
    });

    it('pauses when an interruption begins', async () => {
      const handler = await remoteDuckHandler();

      handler({ paused: true, permanent: false });

      expect(__player.calls('pause')).toHaveLength(1);
      expect(__player.calls('play')).toHaveLength(0);
    });

    it('stays paused on a permanent focus loss', async () => {
      const handler = await remoteDuckHandler();

      handler({ paused: true, permanent: true });

      expect(__player.calls('play')).toHaveLength(0);
      expect(__player.calls('pause')).toHaveLength(0);
    });

    it('does not fight autoHandleInterruptions: it only calls play on resume, never pause', async () => {
      const handler = await remoteDuckHandler();

      handler({ paused: false, permanent: false });

      expect(__player.calls('play')).toHaveLength(1);
      expect(__player.calls('pause')).toHaveLength(0);
    });
  });
});

describe('remote skip commands', () => {
  const player = trackPlayerMocks;

  const RESTART_THRESHOLD_SECONDS = RESTART_THRESHOLD_MS / 1000;

  function numberedPreviewTrack(n: number): PlaybackTrack {
    return previewTrack({
      source: { kind: 'preview', previewUrl: `https://cdn.example/${n}.mp3` },
      title: `Track ${n}`,
    });
  }

  function nativeError(code: string, message: string): Error {
    return Object.assign(new Error(message), { code });
  }

  async function remoteHandler(event: unknown): Promise<() => void> {
    await playbackService();
    const registration = __player
      .calls('addEventListener')
      .find(([registered]: [unknown]) => registered === event);
    if (!registration) throw new Error(`no ${String(event)} listener was registered`);
    return registration[1];
  }

  function settled(): Promise<void> {
    return flushPromises();
  }

  let recorded: RecordedLogs;

  beforeEach(() => {
    notifyIdentityChange(asUserId('user-1'));
    player.getProgress.mockResolvedValue({ position: 0, duration: 200, buffered: 0 });
    recorded = recordLogs();
  });

  afterEach(() => {
    jest.restoreAllMocks();
    testStores().error.getState().clear();
    useQueueStore.getState().clearQueue();
  });

  describe('playbackService — a rejected remote skip is reported, not swallowed (#1742)', () => {
    it('surfaces a bridge failure on the current track when a hardware next rejects', async () => {
      useQueueStore
        .getState()
        .loadQueue([numberedPreviewTrack(1), numberedPreviewTrack(2)], 0, null);
      const skipNext = await remoteHandler(Event.RemoteNext);
      __player.failNext('skipToNext', new Error('bridge hiccup'));

      skipNext();
      await settled();

      expect(testStores().error.getState()).toMatchObject({
        key: trackKey(numberedPreviewTrack(1)),
        kind: 'queue_update_failed',
        message: QUEUE_UPDATE_FAILED_MESSAGE,
      });
      expect(recorded.warnings).toContainEqual([
        '[playback] native queue mutation failed',
        expect.objectContaining({ op: 'remoteSkipNext', kind: 'transient' }),
      ]);
    });

    it('classifies a stale-index rejection from a hardware previous as permanent drift', async () => {
      useQueueStore.getState().loadQueue([numberedPreviewTrack(1)], 0, null);
      const skipPrevious = await remoteHandler(Event.RemotePrevious);
      __player.failNext(
        'skipToPrevious',
        nativeError('index_out_of_bounds', 'The index is out of bounds'),
      );

      skipPrevious();
      await settled();

      expect(testStores().error.getState()).toMatchObject({
        key: trackKey(numberedPreviewTrack(1)),
        kind: 'queue_out_of_sync',
        message: QUEUE_OUT_OF_SYNC_MESSAGE,
      });
      expect(recorded.warnings).toContainEqual([
        '[playback] native queue mutation failed',
        expect.objectContaining({
          op: 'remoteSkipPrevious',
          kind: 'permanent',
          code: 'index_out_of_bounds',
        }),
      ]);
    });

    it('reports a restart seek the player rejects past the threshold', async () => {
      player.getProgress.mockResolvedValue({
        position: RESTART_THRESHOLD_SECONDS + 1,
        duration: 200,
        buffered: 0,
      });
      useQueueStore.getState().loadQueue([numberedPreviewTrack(1)], 0, null);
      const skipPrevious = await remoteHandler(Event.RemotePrevious);
      __player.failNext('seekTo', new Error('seek refused'));

      skipPrevious();
      await settled();

      expect(testStores().error.getState().key).toBe('preview:https://cdn.example/1.mp3');
      expect(recorded.warnings).toContainEqual([
        '[playback] native queue mutation failed',
        expect.objectContaining({ op: 'remoteSkipPrevious', kind: 'transient' }),
      ]);
    });

    it('still restarts the current track rather than stepping back past the threshold', async () => {
      player.getProgress.mockResolvedValue({
        position: RESTART_THRESHOLD_SECONDS + 1,
        duration: 200,
        buffered: 0,
      });
      const skipPrevious = await remoteHandler(Event.RemotePrevious);

      skipPrevious();
      await settled();

      expect(__player.calls('seekTo')).toEqual([[0]]);
      expect(__player.calls('skipToPrevious')).toHaveLength(0);
      expect(recorded.warnings).toEqual([]);
    });
  });
});

describe('playbackService — handler rejections are reported, not left unhandled (#543)', () => {
  const RECOVER_TRACK_1 = 'POST /v1/tracks/trk-1/audio/recover';
  const unhandled: unknown[] = [];
  const onUnhandled = (reason: unknown): void => {
    unhandled.push(reason);
  };
  let recorded: RecordedLogs;

  async function handlerFor(event: unknown): Promise<(data?: unknown) => void> {
    await playbackService();
    const registration = __player
      .calls('addEventListener')
      .find(([registered]: [unknown]) => registered === event);
    if (!registration) throw new Error(`no ${String(event)} listener was registered`);
    return registration[1];
  }

  async function settle(): Promise<void> {
    await flushPromises();
    await flushPromises();
  }

  beforeEach(() => {
    notifyIdentityChange(asUserId('user-1'));
    unhandled.length = 0;
    process.on('unhandledRejection', onUnhandled);
    recorded = recordLogs();
    useQueueStore.getState().loadQueue([libraryTrackWithId('trk-1')], 0, null);
  });

  afterEach(async () => {
    process.off('unhandledRejection', onUnhandled);
    jest.restoreAllMocks();
    testStores().error.getState().clear();
    await resetPlaybackForSignOut(useQueueStore);
  });

  it('reports a failed repair to streaming from a PlaybackError', async () => {
    const [first, failing] = [libraryTrackWithId('trk-0'), libraryTrackWithId('trk-1')];
    useQueueStore.getState().loadQueue([first, failing], 0, null);
    const memory = createMemoryPlaybackPort({ audioUrls: cdnAudioUrls(['trk-1']) });
    let streamingUnavailable = false;
    session = createTestSession({
      ...memory,
      fetchAudioUrls: (ids) =>
        streamingUnavailable
          ? Promise.reject(new Error('presign unavailable'))
          : memory.fetchAudioUrls(ids),
      audioRequestHeaders: () =>
        streamingUnavailable
          ? Promise.reject(new Error('headers unavailable'))
          : memory.audioRequestHeaders(),
    });
    trackPlayerMocks.getQueue.mockResolvedValueOnce([
      { id: trackKey(first) },
      { id: trackKey(failing) },
    ]);
    await prefetchNext(useQueueStore, 0);
    expect(wasSwappedToLocal(asTrackId('trk-1'))).toBe(true);
    streamingUnavailable = true;
    useQueueStore.getState().skipToIndex(1);
    const onError = await handlerFor(Event.PlaybackError);

    onError({ code: 'android-io-bad-http-status', message: 'Response code: 403' });
    await settle();

    expect(unhandled).toEqual([]);
    expect(recorded.warnings).toContainEqual([
      '[playback] native queue mutation failed',
      expect.objectContaining({ op: 'handlePlaybackError' }),
    ]);
  });

  it.each([
    ['pause', Event.RemotePause, 'remotePause'],
    ['play', Event.RemotePlay, 'remotePlay'],
    ['seekTo', Event.RemoteSeek, 'remoteSeek'],
  ])('reports a rejected %s from its remote handler', async (method, event, op) => {
    const handler = await handlerFor(event);
    __player.failNext(method, new Error('bridge hiccup'));

    handler({ position: 5 });
    await settle();

    expect(unhandled).toEqual([]);
    expect(recorded.warnings).toContainEqual([
      '[playback] native queue mutation failed',
      expect.objectContaining({ op }),
    ]);
  });

  it('reports a rejected pause from a RemoteDuck interruption', async () => {
    const handler = await handlerFor(Event.RemoteDuck);
    __player.failNext('pause', new Error('bridge hiccup'));

    handler({ paused: true, permanent: false });
    await settle();

    expect(unhandled).toEqual([]);
    expect(recorded.warnings).toContainEqual([
      '[playback] native queue mutation failed',
      expect.objectContaining({ op: 'remoteDuckPause' }),
    ]);
  });

  it('logs a redacted warning and counts a failed audio recovery', async () => {
    __http.replyAll({ status: 500, body: 'https://cdn.example/a.mp3?X-Amz-Signature=deadbeef' });
    const onError = await handlerFor(Event.PlaybackError);

    onError({ code: 'android-io-bad-http-status', message: 'Response code: 403' });
    await settle();

    expect(__http.countFor(RECOVER_TRACK_1)).toBe(1);
    expect(recorded.warnings).toContainEqual([
      '[playback] audio recovery failed',
      expect.any(Object),
    ]);
    expect(recorded.text()).not.toMatch(SIGNED_URL_PATTERN);
  });
});

describe('the widget snapshot publisher the service starts at boot', () => {
  it('publishes the now-playing track to the widget once the service has booted', async () => {
    const snapshots: string[] = [];
    const widget: WidgetBridge = {
      writeSnapshot: (json) => {
        snapshots.push(json);
      },
      writeCoverFromUrl: () => Promise.resolve(),
      reloadWidget: () => undefined,
    };
    notifyIdentityChange(asUserId('user-1'));
    await createPlaybackService({
      session,
      widget,
      audioReplaced: createAudioReplacements(),
      queue: useQueueStore,
    })();

    useQueueStore
      .getState()
      .loadQueue(
        [{ ...libraryTrackWithId('boot-1'), title: 'Midnight City', artworkUrl: null }],
        0,
        null,
      );
    await flushPromises();

    const published = snapshots.map((json) => JSON.parse(json));
    expect(published).toContainEqual(
      expect.objectContaining({
        signedIn: true,
        nowPlaying: expect.objectContaining({ title: 'Midnight City' }),
      }),
    );
  });
});
