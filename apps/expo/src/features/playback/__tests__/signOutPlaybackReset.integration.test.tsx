import { testQueue } from '@testing/fakes/playback/testQueue';
import React from 'react';
import type { AuthChangeEvent, Session } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import { Event } from 'react-native-track-player';
import { listenerFor, trackPlayerMocks } from '@testing/fakes/trackPlayerDouble';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';
import { asTrackId } from '@shared/catalog';
import { useSession } from '@shared/auth';
import { TestServices } from '@testing/test/services';
import { usePlayback } from '@features/playback/view/usePlayback';
import { prefetchNext as prefetchNextOn } from '@features/playback/adapters/native/audioPrefetch';
import { TrackPlayerPlaybackProvider } from '@features/playback/view/TrackPlayerPlaybackProvider';
import { registerPlaybackService as registerPlaybackServiceOn } from '@features/playback/adapters/native/registerPlaybackService';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { createTrackPlayerPlayback } from '@features/playback/adapters/native/trackPlayerPlayback';
import type { PlaybackPort, AudioReplacements } from '@features/playback/ports/ports';
import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import {
  createTestPlaybackService,
  createTestSession,
  createMemoryPlaybackPort,
  playerContext,
  audioReplacements,
} from '@features/playback/__tests__/fakes';
import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { fileSystemDouble } from '@testing/fakes/files/expoFileSystemDouble';
import { scriptedAuth, type ScriptedAuth } from '@testing/scriptedAuth';
import { flushPromises } from '@testing/flushPromises';
import { rawUser } from '@testing/typedDoubles';
const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

const USER_A = rawUser({ id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' });
const USER_B = rawUser({ id: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb' });

const A_TRACK = libraryTrack({ title: 'Private Track Of A' });

const MS_PER_SECOND = 1000;
const SESSION_LIFETIME_SECONDS = 3600;
const RESET_CALLS_AFTER_RETRY = 2;

interface WrapperProps {
  children: React.ReactNode;
}

interface Unmountable {
  unmount: () => void;
}

interface Deferred {
  promise: Promise<void>;
  resolve: () => void;
}

function sessionFor(user: Session['user']): Session {
  return {
    access_token: `token-${user.id}`,
    refresh_token: `refresh-${user.id}`,
    expires_at: Math.floor(Date.now() / MS_PER_SECOND) + SESSION_LIFETIME_SECONDS,
    expires_in: SESSION_LIFETIME_SECONDS,
    token_type: 'bearer',
    user,
  };
}

let auth: ScriptedAuth;

async function bootSession(initial: Session | null) {
  auth = scriptedAuth(initial);
  const queryClient = new QueryClient();
  const hook = renderHook(() => useSession(), {
    wrapper: ({ children }: WrapperProps) => (
      <TestServices auth={auth.appAuth}>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </TestServices>
    ),
  });
  await waitFor(() => expect(hook.result.current.status).not.toBe('loading'));
  return hook;
}

function emitAuth(event: AuthChangeEvent, session: Session | null): void {
  auth.emit(event, session);
}

function remoteHandler(event: string): (data?: unknown) => void {
  return listenerFor(event);
}

async function flushNativeQueue(): Promise<void> {
  await act(async () => {
    await flushPromises();
  });
}

let stopService: (() => void) | null = null;
let currentPort: PlaybackPort;
let nativeSession: NativeSession;

function useMemoryPort(port: PlaybackPort): void {
  currentPort = port;
  nativeSession = createTestSession(port);
}

function registerPlaybackService(
  replacements: AudioReplacements,
  queue: QueueStoreAccess,
): () => void {
  return registerPlaybackServiceOn(nativeSession, replacements, queue);
}

function prefetchNext(queue: QueueStoreAccess, activeIndex: number): Promise<void> {
  return prefetchNextOn(nativeSession, queue, activeIndex);
}

function playbackService(): Promise<void> {
  return createTestPlaybackService(nativeSession)();
}

function Player({ children }: React.PropsWithChildren): React.ReactElement {
  const [Wrapper] = React.useState(() =>
    playerContext(createTrackPlayerPlayback(nativeSession, testQueue), undefined, currentPort),
  );
  return <Wrapper>{children}</Wrapper>;
}

beforeEach(() => {
  useMemoryPort(createMemoryPlaybackPort());
  act(() => {
    testQueue.getState().clearQueue();
  });
});

afterEach(() => {
  stopService?.();
  stopService = null;
});

describe('sign-out resets the previous user playback (#827)', () => {
  it("after A signs out mid-playback and B signs in, neither the queue store nor the native player keep A's track", async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));

    act(() => {
      testQueue.getState().loadQueue([A_TRACK], 0, null);
    });
    expect(testQueue.getState().currentTrack()).toEqual(A_TRACK);

    emitAuth('SIGNED_OUT', null);
    emitAuth('SIGNED_IN', sessionFor(USER_B));
    await flushNativeQueue();

    const queue = testQueue.getState();
    expect(queue.tracks).toEqual([]);
    expect(queue.currentIndex).toBe(-1);
    expect(queue.currentTrack()).toBeNull();
    expect(__player.calls('reset').length).toBeGreaterThanOrEqual(1);

    session.unmount();
  });

  it("a direct account switch (A to B with no signed-out step) also drops A's queue", async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));
    act(() => {
      testQueue.getState().loadQueue([A_TRACK], 0, null);
    });

    emitAuth('SIGNED_IN', sessionFor(USER_B));
    await flushNativeQueue();

    expect(testQueue.getState().tracks).toEqual([]);
    expect(__player.calls('reset')).toHaveLength(1);

    session.unmount();
  });

  it("a mounted player stops displaying A's track once B signs in directly", async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));
    const player = renderHook(() => usePlayback().track, {
      wrapper: ({ children }: WrapperProps) => (
        <TestServices auth={auth.appAuth}>
          <QueryClientProvider client={new QueryClient()}>
            <Player>
              <TrackPlayerPlaybackProvider>{children}</TrackPlayerPlaybackProvider>
            </Player>
          </QueryClientProvider>
        </TestServices>
      ),
    });
    act(() => {
      testQueue.getState().loadQueue([A_TRACK], 0, null);
    });
    expect(player.result.current?.title).toBe('Private Track Of A');

    emitAuth('SIGNED_IN', sessionFor(USER_B));
    await flushNativeQueue();

    expect(player.result.current).toBeNull();

    player.unmount();
    session.unmount();
  });

  it('a token refresh for the same user keeps the queue and the native player untouched', async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));
    act(() => {
      testQueue.getState().loadQueue([A_TRACK], 0, null);
    });

    emitAuth('TOKEN_REFRESHED', sessionFor(USER_A));
    await flushNativeQueue();

    expect(testQueue.getState().currentTrack()).toEqual(A_TRACK);
    expect(__player.calls('reset')).toHaveLength(0);

    session.unmount();
  });
});

describe('a native reset that fails during sign-out (#1728)', () => {
  let logs: RecordedLogs;

  beforeEach(() => {
    logs = recordLogs();
  });

  function nativeError(code: string, message: string): Error {
    return Object.assign(new Error(message), { code });
  }

  async function signOutOfA(): Promise<Unmountable> {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));
    act(() => {
      testQueue.getState().loadQueue([A_TRACK], 0, null);
    });
    emitAuth('SIGNED_OUT', null);
    await flushNativeQueue();
    return session;
  }

  it("retries the reset, so one stalled bridge call cannot leave A's queue on the player", async () => {
    __player.failNext('reset', new Error('bridge stalled'));

    const session = await signOutOfA();

    expect(__player.calls('reset')).toHaveLength(RESET_CALLS_AFTER_RETRY);
    expect(logs.warnings).toContainEqual([
      '[playback] native queue mutation failed',
      expect.objectContaining({ op: 'signOutReset', kind: 'transient' }),
    ]);

    session.unmount();
  });

  it('reports a reset that never lands, classified, rather than discarding the rejection', async () => {
    const stuck = nativeError('player_not_initialized', 'not initialized');
    const nativeReset = trackPlayerMocks.reset;
    nativeReset.mockRejectedValueOnce(stuck).mockRejectedValueOnce(stuck);

    const session = await signOutOfA();

    expect(logs.warnings).toContainEqual([
      '[playback] native queue mutation failed',
      expect.objectContaining({
        op: 'signOutResetRetry',
        kind: 'permanent',
        code: 'player_not_initialized',
      }),
    ]);
    expect(__player.calls('reset')).toHaveLength(RESET_CALLS_AFTER_RETRY);

    session.unmount();
  });
});

describe("A's prefetched audio leaves the device with A (#1722)", () => {
  const CACHE_DIR_URI = 'file:///cache/audio-prefetch';
  const NEXT_ID = 'trk-of-a-2';

  const __fs = fileSystemDouble;

  function cachedNames(): string[] {
    return Object.keys(__fs.allFiles())
      .filter((uri) => uri.startsWith(`${CACHE_DIR_URI}/`))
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

  beforeEach(() => {
    useMemoryPort(
      createMemoryPlaybackPort({
        audioUrls: { [NEXT_ID]: { url: `https://cdn.example/${NEXT_ID}.mp3`, version: 'v1' } },
      }),
    );
  });

  it('wipes the audio-prefetch directory when A signs out', async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));
    __fs.seedFile(`${CACHE_DIR_URI}/trk-of-a.v1.mp3`, "A's audio");

    emitAuth('SIGNED_OUT', null);
    await flushNativeQueue();

    expect(cachedNames()).toEqual([]);

    session.unmount();
  });

  it('wipes it on a direct switch from A to B, with no signed-out step', async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));
    __fs.seedFile(`${CACHE_DIR_URI}/trk-of-a.v1.mp3`, "A's audio");

    emitAuth('SIGNED_IN', sessionFor(USER_B));
    await flushNativeQueue();

    expect(cachedNames()).toEqual([]);

    session.unmount();
  });

  it('leaves nothing behind when a download that outlives its abort finally lands', async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);
    const session = await bootSession(sessionFor(USER_A));
    act(() => {
      testQueue
        .getState()
        .loadQueue(
          [A_TRACK, libraryTrack({ source: { kind: 'library', trackId: asTrackId(NEXT_ID) } })],
          0,
          null,
        );
    });
    const started = deferred();
    const finishes = deferred();
    __fs.scriptNextDownload(async (_url, dest) => {
      started.resolve();
      await finishes.promise;
      __fs.seedFile(dest.uri, "A's audio");
      return { uri: dest.uri };
    });

    const prefetch = prefetchNext(testQueue, 0);
    await started.promise;
    emitAuth('SIGNED_OUT', null);
    await flushNativeQueue();
    finishes.resolve();
    await prefetch;
    await flushNativeQueue();

    expect(cachedNames()).toEqual([]);

    session.unmount();
  });
});

describe('remote controls are inert while no user is signed in (#827)', () => {
  it('RemotePlay, RemoteNext, RemotePrevious and RemoteSeek do nothing after sign-out', async () => {
    await playbackService();
    const session = await bootSession(sessionFor(USER_A));
    emitAuth('SIGNED_OUT', null);
    __player.setProgress({ position: 1 });

    remoteHandler(Event.RemotePlay)();
    remoteHandler(Event.RemoteNext)();
    remoteHandler(Event.RemotePrevious)();
    remoteHandler(Event.RemoteSeek)({ position: 30 });
    remoteHandler(Event.RemoteDuck)({ paused: false, permanent: false });
    await flushNativeQueue();

    expect(__player.calls('play')).toHaveLength(0);
    expect(__player.calls('skipToNext')).toHaveLength(0);
    expect(__player.calls('skipToPrevious')).toHaveLength(0);
    expect(__player.calls('seekTo')).toHaveLength(0);

    session.unmount();
  });

  it('RemotePause still pauses while signed out, so audio can always be stopped', async () => {
    await playbackService();
    const session = await bootSession(null);

    remoteHandler(Event.RemotePause)();

    expect(__player.calls('pause')).toHaveLength(1);

    session.unmount();
  });

  it('RemotePlay resumes again once the next user has signed in', async () => {
    await playbackService();
    const session = await bootSession(sessionFor(USER_A));
    emitAuth('SIGNED_OUT', null);

    remoteHandler(Event.RemotePlay)();
    expect(__player.calls('play')).toHaveLength(0);

    emitAuth('SIGNED_IN', sessionFor(USER_B));
    remoteHandler(Event.RemotePlay)();
    expect(__player.calls('play')).toHaveLength(1);

    session.unmount();
  });
});
