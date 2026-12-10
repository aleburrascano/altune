import { testQueue } from '@testing/fakes/playback/testQueue';
import { parseJson, recordedRequests } from '@testing/typedDoubles';
import { act, waitFor } from '@testing-library/react-native';
import { Event } from 'react-native-track-player';
import { trackPlayerDouble, trackPlayerMocks } from '@testing/fakes/trackPlayerDouble';

import { trackKey } from '@shared/catalog';
import { signInTestUser } from '@testing/signInTestUser';

import type { PlaybackPort } from '@features/playback/ports/ports';
import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import { prefetchNext as prefetchNextOn } from '@features/playback/adapters/native/audioPrefetch';
import { reportQueueFailure as reportQueueFailureOn } from '@features/playback/adapters/native/queue/failureReport';
import {
  loadNativeQueue as loadNativeQueueOn,
  type LoadNativeTrackOptions,
} from '@features/playback/adapters/native/loadNativeTrack';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import {
  recordPresignFailed as recordPresignFailedOn,
  recordPresignOk as recordPresignOkOn,
  recordQueueRestoreFailure as recordQueueRestoreFailureOn,
  recordQueueSaveFailure as recordQueueSaveFailureOn,
  recordQueueStateRejected as recordQueueStateRejectedOn,
  type QueueRestoreStage,
} from '@features/playback/core/playbackHealth';
import {
  PLAYBACK_HEALTH_BATCH,
  resetPlaybackHealth,
  flushPlaybackHealth,
  createTestPlaybackService,
  createTestSession,
  createMemoryPlaybackPort,
  testStores,
  type MemoryPlaybackSeed,
} from '@features/playback/__tests__/fakes';
import {
  previewTrack,
  libraryTrackWithId,
  cdnAudioUrls,
} from '@features/playback/__tests__/fixtures';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import {
  driveAppState,
  type AppStateDriver,
} from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const player = trackPlayerMocks;
const __player = trackPlayerDouble;
let session: NativeSession;

function installMemoryPort(
  seed: MemoryPlaybackSeed = {},
  override: Partial<PlaybackPort> = {},
): PlaybackPort {
  const fake = { ...createMemoryPlaybackPort(seed), ...override };
  session = createTestSession(fake);
  return fake;
}

function prefetchNext(queue: QueueStoreAccess, activeIndex: number): Promise<void> {
  return prefetchNextOn(session, queue, activeIndex);
}

function loadNativeQueue(
  tracks: Parameters<typeof loadNativeQueueOn>[1],
  startIndex: number,
  options?: LoadNativeTrackOptions,
): Promise<void> {
  return loadNativeQueueOn(session, tracks, startIndex, options);
}

function playbackService(): Promise<void> {
  return createTestPlaybackService(session)();
}

function reportQueueFailure(
  key: Parameters<typeof reportQueueFailureOn>[1],
  op: string,
  err: unknown,
): void {
  reportQueueFailureOn(testStores(), key, op, err);
}

function recordPresignFailed(): void {
  recordPresignFailedOn(testStores().health);
}

function recordPresignOk(): void {
  recordPresignOkOn(testStores().health);
}

function recordQueueSaveFailure(): void {
  recordQueueSaveFailureOn(testStores().health);
}

function recordQueueStateRejected(): void {
  recordQueueStateRejectedOn(testStores().health);
}

function recordQueueRestoreFailure(stage: QueueRestoreStage): void {
  recordQueueRestoreFailureOn(testStores().health, stage);
}
const { __http } = require('@testing/doubles/fetch.js');
const HEALTH_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;
let app: AppStateDriver;

async function settleRequests(): Promise<void> {
  await act(async () => {
    await flushPromises();
  });
}

interface SentRequest {
  path: string;
  body: string;
}
const TWO_REQUESTS = 2;
const EXTRA_OUTCOMES = 3;
const FAILURE_EVERY = 5;

function healthRequests(): SentRequest[] {
  return recordedRequests<SentRequest>().filter((request) => isEventPath(request.path));
}

async function sentPayloads(expected = 1): Promise<Record<string, unknown>[]> {
  await settleRequests();
  await waitFor(() => expect(healthRequests().length).toBeGreaterThanOrEqual(expected));
  return healthRequests().map((request) => {
    const event = parseJson<{ type: string; payload?: Record<string, unknown> }>(request.body);
    expect(event.type).toBe('playback_health');
    const counts = { ...event.payload };
    delete counts.session_id;
    return counts;
  });
}

beforeEach(async () => {
  await signInTestUser();
  resetPlaybackHealth();
  testQueue.getState().clearQueue();
  __http.reply(HEALTH_ROUTE, { status: HTTP_ACCEPTED });
  installMemoryPort({ audioUrls: cdnAudioUrls(['t0', 't1', 't2', 't3']) });
  player.getQueue.mockResolvedValue([]);
  recordLogs();
  app = driveAppState();
});

afterEach(() => {
  jest.restoreAllMocks();
});

describe('playback health metric', () => {
  it('records a failed prefetch by stage', async () => {
    installMemoryPort({}, { fetchAudioUrls: () => Promise.reject(new Error('network down')) });
    testQueue.getState().loadQueue([libraryTrackWithId('t0'), libraryTrackWithId('t1')], 0, null);

    await prefetchNext(testQueue, 0);
    flushPlaybackHealth();

    expect(await sentPayloads()).toEqual([expect.objectContaining({ prefetch_failed_resolve: 1 })]);
    expect((await sentPayloads())[0]).toMatchObject({ prefetch_ok: 0 });
  });

  it('records a successful prefetch', async () => {
    const [active, next] = [libraryTrackWithId('t0'), libraryTrackWithId('t1')];
    testQueue.getState().loadQueue([active, next], 0, null);
    player.getQueue.mockResolvedValue([{ id: trackKey(active) }, { id: trackKey(next) }]);

    await prefetchNext(testQueue, 0);
    flushPlaybackHealth();

    expect(await sentPayloads()).toEqual([
      {
        prefetch_ok: 1,
        prefetch_failed_resolve: 0,
        prefetch_failed_download: 0,
        prefetch_failed_swap: 0,
        presign_ok: 0,
        presign_failed: 0,
        queue_rebuild_natural: 0,
        queue_rebuild_play_order: 0,
        queue_rebuild_exhausted: 0,
        playback_failed_network: 0,
        playback_failed_auth: 0,
        playback_failed_not_found: 0,
        playback_failed_decode: 0,
        playback_failed_queue_out_of_sync: 0,
        playback_failed_queue_update_failed: 0,
        playback_failed_unknown: 0,
        audio_recovery_failed: 0,
        play_attempt: 0,
        play_ok: 0,
        play_start_fast: 0,
        play_start_slow: 0,
        queue_save_failed: 0,
        queue_restore_failed_fetch: 0,
        queue_restore_failed_placeholder: 0,
        queue_restore_failed_tracks: 0,
        queue_restore_failed_rebuild: 0,
        queue_restore_failed_native: 0,
        queue_state_rejected: 0,
      },
    ]);
  });

  it('records presign success and failure from queue loads', async () => {
    const tracks = [libraryTrackWithId('t0'), libraryTrackWithId('t1')];
    testQueue.getState().loadQueue(tracks, 0, null);

    await loadNativeQueue(tracks, 0, { autoplay: false });
    installMemoryPort({}, { fetchAudioUrls: () => Promise.reject(new Error('presign 503')) });
    await loadNativeQueue(tracks, 0, { autoplay: false });
    flushPlaybackHealth();

    expect(await sentPayloads()).toEqual([
      expect.objectContaining({ presign_ok: 1, presign_failed: 1 }),
    ]);
  });

  it('sends one aggregate event per batch, not one per outcome', async () => {
    for (let i = 0; i < PLAYBACK_HEALTH_BATCH * TWO_REQUESTS + EXTRA_OUTCOMES; i++) {
      if (i % FAILURE_EVERY !== 0) recordPresignOk();
      else recordPresignFailed();
    }

    const payloads = await sentPayloads(TWO_REQUESTS);
    expect(payloads).toHaveLength(TWO_REQUESTS);
    expect(payloads[0]).toMatchObject({ presign_ok: 20, presign_failed: 5 });
  });

  it('flushes the partial batch when the app goes to the background', async () => {
    recordPresignFailed();
    expect(await sentPayloads(0)).toEqual([]);

    app.change('background');

    expect(await sentPayloads()).toEqual([expect.objectContaining({ presign_failed: 1 })]);
  });

  it('sends nothing when there is nothing to report, and swallows a failed send', async () => {
    flushPlaybackHealth();
    expect(await sentPayloads(0)).toEqual([]);

    __http.reset();
    __http.fail(HEALTH_ROUTE);
    recordPresignOk();
    expect(() => flushPlaybackHealth()).not.toThrow();
    await settleRequests();
    expect(__http.countFor(HEALTH_ROUTE)).toBe(1);
    flushPlaybackHealth();
    await settleRequests();
    expect(__http.countFor(HEALTH_ROUTE)).toBe(1);
  });
});

describe('playback health metric — user-visible failures', () => {
  interface PlaybackErrorData {
    code: string;
    message: string;
  }
  type PlaybackErrorHandler = (data: PlaybackErrorData) => void;

  function isPlaybackErrorHandler(value: unknown): value is PlaybackErrorHandler {
    return typeof value === 'function';
  }

  async function firePlaybackError(code: string, message: string): Promise<void> {
    await playbackService();
    const registration = __player
      .calls('addEventListener')
      .find(([event]) => event === Event.PlaybackError);
    if (!registration) throw new Error('no PlaybackError listener was registered');
    const handler: PlaybackErrorHandler | unknown = registration[1];
    if (!isPlaybackErrorHandler(handler)) throw new Error('PlaybackError listener is not callable');
    handler({ code, message });
    await flushPromises();
  }

  function nativeError(code: string): Error {
    return Object.assign(new Error(`native ${code}`), { code });
  }

  it('records a native playback error under its classified kind', async () => {
    testQueue.getState().loadQueue([previewTrack()], 0, null);

    await firePlaybackError('android-io-bad-http-status', 'Response code: 403');
    flushPlaybackHealth();

    expect(await sentPayloads()).toEqual([expect.objectContaining({ playback_failed_auth: 1 })]);
  });

  it('records a playback error no track can be attributed to', async () => {
    await firePlaybackError('android-decoding-failed', 'Source error');
    flushPlaybackHealth();

    expect(testQueue.getState().currentTrack()).toBeNull();
    expect(await sentPayloads()).toEqual([expect.objectContaining({ playback_failed_decode: 1 })]);
  });

  it('records a failed native queue mutation by its permanent or transient classification', async () => {
    const key = trackKey(previewTrack());

    reportQueueFailure(key, 'skipNext', nativeError('no_current_item'));
    reportQueueFailure(null, 'signOutReset', new Error('bridge is busy'));
    flushPlaybackHealth();

    expect(await sentPayloads()).toEqual([
      expect.objectContaining({
        playback_failed_queue_out_of_sync: 1,
        playback_failed_queue_update_failed: 1,
      }),
    ]);
  });

  it('counts a native error whose audio recovery request fails', async () => {
    const { __http } = jest.requireActual('@testing/doubles/fetch.js');
    __http.replyAll({ status: 500 });
    testQueue.getState().loadQueue([libraryTrackWithId('trk-1')], 0, null);

    await firePlaybackError('android-io-bad-http-status', 'Response code: 403');
    flushPlaybackHealth();

    expect(await sentPayloads()).toEqual([
      expect.objectContaining({ playback_failed_auth: 1, audio_recovery_failed: 1 }),
    ]);
  });
});

describe('queue save and restore counters', () => {
  it('counts a save failure and a rejected state', async () => {
    recordQueueSaveFailure();
    recordQueueStateRejected();
    flushPlaybackHealth();

    expect(await sentPayloads()).toEqual([
      expect.objectContaining({ queue_save_failed: 1, queue_state_rejected: 1 }),
    ]);
  });

  it.each<QueueRestoreStage>(['fetch', 'placeholder', 'tracks', 'rebuild', 'native'])(
    'counts a restore failure at the %s stage',
    async (stage) => {
      recordQueueRestoreFailure(stage);
      flushPlaybackHealth();

      expect(await sentPayloads()).toEqual([
        expect.objectContaining({ [`queue_restore_failed_${stage}`]: 1 }),
      ]);
    },
  );
});
