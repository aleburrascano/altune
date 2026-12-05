import { act, renderHook as renderHookBare } from '@testing-library/react-native';

import type { PlaybackContextValue } from '@features/playback/ports/ports';
import { makeIdlePlayback } from '@testing/factories';
import { fakeOf, setGlobal } from '@testing/typedDoubles';

import { useMediaSession } from '@features/playback/view/useMediaSession';
import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { testStores, withNativePlayback } from '@features/playback/__tests__/fakes';

const FAST_RATE = 1.5;
const POSITION_10_S_MS = 10_000;
const POSITION_15_S_MS = 15_000;
const POSITION_30_S_MS = 30_000;
const POSITION_50_S_MS = 50_000;
const POSITION_70_S_MS = 70_000;
const POSITION_200_S_MS = 200_000;
const THROTTLE_STEP_MS = 100;
const THROTTLE_LAST_MS = 900;
const SECOND_CALL = 2;

interface HookOptions<Props> {
  initialProps?: Props;
}

function renderHook<Result, Props>(
  callback: (props: Props) => Result,
  options: HookOptions<Props> = {},
) {
  return renderHookBare(callback, { ...options, wrapper: withNativePlayback });
}

class FakeMediaSession {
  metadata: MediaMetadata | null = null;
  playbackState: MediaSessionPlaybackState = 'none';
  handlers = new Map<MediaSessionAction, MediaSessionActionHandler | null>();
  setPositionState = jest.fn();

  setActionHandler(action: MediaSessionAction, handler: MediaSessionActionHandler | null): void {
    this.handlers.set(action, handler);
  }

  fire(action: MediaSessionAction, details: Partial<MediaSessionActionDetails> = {}): void {
    this.handlers.get(action)?.(fakeOf<MediaSessionActionDetails>({ action, ...details }));
  }
}

function asSession(session: FakeMediaSession): MediaSession {
  return fakeOf<MediaSession>(session);
}

function fakeMetadataInit(this: MediaMetadata, init: MediaMetadataInit) {
  Object.assign(this, init);
}

function playbackFixture(overrides: Partial<PlaybackContextValue> = {}): PlaybackContextValue {
  return makeIdlePlayback({
    status: 'playing',
    track: libraryTrack(),
    durationMs: 200_000,
    ...overrides,
  });
}

beforeEach(() => {
  testStores().rate.getState().setRate(1);
  setGlobal('MediaMetadata', fakeMetadataInit);
});

describe('useMediaSession', () => {
  it('does nothing when the browser has no MediaSession support', () => {
    expect(() => renderHook(() => useMediaSession(playbackFixture(), undefined))).not.toThrow();
  });

  it('publishes the current track as media session metadata with artwork', () => {
    const session = new FakeMediaSession();
    const track = libraryTrack({
      title: 'A Song',
      artist: 'A Band',
      artworkUrl: 'https://cdn/art.png',
    });

    renderHook(() => useMediaSession(playbackFixture({ track }), asSession(session)));

    expect(session.metadata).toMatchObject({
      title: 'A Song',
      artist: 'A Band',
      artwork: [{ src: 'https://cdn/art.png', sizes: '512x512', type: '' }],
    });
  });

  it('omits artwork when the track has none', () => {
    const session = new FakeMediaSession();
    const track = libraryTrack({ artworkUrl: null });

    renderHook(() => useMediaSession(playbackFixture({ track }), asSession(session)));

    expect(session.metadata).toMatchObject({ artwork: [] });
  });

  it.each([
    ['playing', 'playing'],
    ['paused', 'paused'],
    ['loading', 'paused'],
  ] as const)(
    'reports the browser playback state %s for playback status %s',
    (status, expected) => {
      const session = new FakeMediaSession();

      renderHook(() => useMediaSession(playbackFixture({ status }), asSession(session)));

      expect(session.playbackState).toBe(expected);
    },
  );

  it('reports no active session once the track clears', () => {
    const session = new FakeMediaSession();

    renderHook(() => useMediaSession(playbackFixture({ track: null }), asSession(session)));

    expect(session.metadata).toBeNull();
    expect(session.playbackState).toBe('none');
  });

  it('sets the position state from position, duration and playback rate', () => {
    const session = new FakeMediaSession();
    testStores().rate.getState().setRate(FAST_RATE);

    renderHook(() =>
      useMediaSession(
        playbackFixture({ positionMs: 42_000, durationMs: 200_000 }),
        asSession(session),
      ),
    );

    expect(session.setPositionState).toHaveBeenCalledWith({
      duration: 200,
      position: 42,
      playbackRate: 1.5,
    });
  });

  it('skips setPositionState while the duration is not finite', () => {
    const session = new FakeMediaSession();

    renderHook(() =>
      useMediaSession(
        playbackFixture({ durationMs: Number.POSITIVE_INFINITY }),
        asSession(session),
      ),
    );

    expect(session.setPositionState).not.toHaveBeenCalled();
  });

  it('routes play and pause handlers to the playback controls', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture();

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('play'));
    act(() => session.fire('pause'));

    expect(playback.resume).toHaveBeenCalledTimes(1);
    expect(playback.pause).toHaveBeenCalledTimes(1);
  });

  it('routes previoustrack and nexttrack handlers to skip controls', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture();

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('previoustrack'));
    act(() => session.fire('nexttrack'));

    expect(playback.skipPrevious).toHaveBeenCalledTimes(1);
    expect(playback.skipNext).toHaveBeenCalledTimes(1);
  });

  it('routes seekto to the requested position', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture();

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('seekto', { seekTime: 30 }));

    expect(playback.seekTo).toHaveBeenCalledWith(POSITION_30_S_MS);
  });

  it('routes seekbackward and seekforward by the default 10 second step', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture({ positionMs: 20_000 });

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('seekbackward', {}));
    act(() => session.fire('seekforward', {}));

    expect(playback.seekTo).toHaveBeenNthCalledWith(1, POSITION_10_S_MS);
    expect(playback.seekTo).toHaveBeenNthCalledWith(SECOND_CALL, POSITION_30_S_MS);
  });

  it('clamps seekbackward to zero and honours a custom seek offset', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture({ positionMs: 5_000 });

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('seekbackward', { seekOffset: 20 }));

    expect(playback.seekTo).toHaveBeenCalledWith(0);
  });

  it('clears its action handlers on unmount', () => {
    const session = new FakeMediaSession();
    const { unmount } = renderHook(() => useMediaSession(playbackFixture(), asSession(session)));
    expect(session.handlers.get('play')).not.toBeNull();

    unmount();

    expect([...session.handlers.values()].every((handler) => handler === null)).toBe(true);
  });
});

describe('useMediaSession from the browser media hub', () => {
  it('republishes metadata when the track changes', () => {
    const session = new FakeMediaSession();
    const { rerender } = renderHook(
      (p: PlaybackContextValue) => useMediaSession(p, asSession(session)),
      {
        initialProps: playbackFixture({ track: libraryTrack({ title: 'First', artist: 'One' }) }),
      },
    );

    rerender(
      playbackFixture({
        track: libraryTrack({ title: 'Second', artist: 'Two', artworkUrl: 'https://cdn/b.png' }),
      }),
    );

    expect(session.metadata).toMatchObject({
      title: 'Second',
      artist: 'Two',
      artwork: [{ src: 'https://cdn/b.png' }],
    });
  });

  it('seeks forward from the latest position after the position advances', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture({ positionMs: 0 });
    const { rerender } = renderHook(
      (p: PlaybackContextValue) => useMediaSession(p, asSession(session)),
      {
        initialProps: playback,
      },
    );

    rerender({ ...playback, positionMs: 60_000 });
    act(() => session.fire('seekforward', {}));

    expect(playback.seekTo).toHaveBeenCalledWith(POSITION_70_S_MS);
  });

  it('routes a media key to the latest playback controls after they change', () => {
    const session = new FakeMediaSession();
    const first = playbackFixture();
    const second = playbackFixture();
    const { rerender } = renderHook(
      (p: PlaybackContextValue) => useMediaSession(p, asSession(session)),
      {
        initialProps: first,
      },
    );

    rerender(second);
    act(() => session.fire('nexttrack'));

    expect(second.skipNext).toHaveBeenCalledTimes(1);
    expect(first.skipNext).not.toHaveBeenCalled();
  });

  it('seeks by the offset the browser asks for instead of the default step', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture({ positionMs: 20_000 });

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('seekbackward', { seekOffset: 5 }));
    act(() => session.fire('seekforward', { seekOffset: 30 }));

    expect(playback.seekTo).toHaveBeenNthCalledWith(1, POSITION_15_S_MS);
    expect(playback.seekTo).toHaveBeenNthCalledWith(SECOND_CALL, POSITION_50_S_MS);
  });

  it('ignores a seekto that carries no seek time', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture();

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('seekto', {}));

    expect(playback.seekTo).not.toHaveBeenCalled();
  });

  it.each([0, Number.NaN, Number.NEGATIVE_INFINITY])(
    'skips setPositionState for a duration of %s',
    (durationMs) => {
      const session = new FakeMediaSession();

      renderHook(() =>
        useMediaSession(playbackFixture({ durationMs, positionMs: 0 }), asSession(session)),
      );

      expect(session.setPositionState).not.toHaveBeenCalled();
    },
  );

  it('clears its action handlers when playback stops and the track clears', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture();
    const { rerender } = renderHook(
      (p: PlaybackContextValue) => useMediaSession(p, asSession(session)),
      {
        initialProps: playback,
      },
    );

    rerender({ ...playback, status: 'idle', track: null });

    expect(session.metadata).toBeNull();
    expect([...session.handlers.values()].every((h) => h === null)).toBe(true);
  });

  it('registers the other handlers when the browser rejects one action', () => {
    const session = new FakeMediaSession();
    session.setActionHandler = jest.fn(
      (action: MediaSessionAction, handler: MediaSessionActionHandler | null) => {
        if (action === 'seekto') throw new TypeError('unsupported action');
        session.handlers.set(action, handler);
      },
    );
    const playback = playbackFixture();

    expect(() => renderHook(() => useMediaSession(playback, asSession(session)))).not.toThrow();
    act(() => session.fire('play'));

    expect(playback.resume).toHaveBeenCalledTimes(1);
  });

  it('ignores a seekto with a non-finite seek time', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture();

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('seekto', { seekTime: Number.NaN }));

    expect(playback.seekTo).not.toHaveBeenCalled();
  });

  it('clamps seekforward to the track duration when it is known and finite', () => {
    const session = new FakeMediaSession();
    const playback = playbackFixture({ positionMs: 195_000, durationMs: 200_000 });

    renderHook(() => useMediaSession(playback, asSession(session)));
    act(() => session.fire('seekforward', {}));

    expect(playback.seekTo).toHaveBeenCalledWith(POSITION_200_S_MS);
  });

  it('survives setPositionState throwing on every call and keeps the action handlers registered', () => {
    const session = new FakeMediaSession();
    session.setPositionState.mockImplementation(() => {
      throw new TypeError('setPositionState is not supported');
    });
    const playback = playbackFixture({ positionMs: 0, durationMs: 200_000 });

    const { rerender } = renderHook(
      (p: PlaybackContextValue) => useMediaSession(p, asSession(session)),
      {
        initialProps: playback,
      },
    );

    expect(() => rerender({ ...playback, positionMs: 60_000 })).not.toThrow();
    expect(() => rerender({ ...playback, positionMs: 120_000 })).not.toThrow();

    expect(session.handlers.get('play')).not.toBeNull();
    act(() => session.fire('play'));
    expect(playback.resume).toHaveBeenCalledTimes(1);
  });

  it('reports at most one position update per throttle window under fake timers', () => {
    jest.useFakeTimers();
    try {
      const session = new FakeMediaSession();
      const playback = playbackFixture({ positionMs: 0, durationMs: 200_000 });
      const { rerender } = renderHook(
        (p: PlaybackContextValue) => useMediaSession(p, asSession(session)),
        {
          initialProps: playback,
        },
      );

      for (let ms = THROTTLE_STEP_MS; ms <= THROTTLE_LAST_MS; ms += THROTTLE_STEP_MS) {
        jest.advanceTimersByTime(THROTTLE_STEP_MS);
        rerender({ ...playback, positionMs: ms });
      }

      expect(session.setPositionState.mock.calls.length).toBeLessThanOrEqual(SECOND_CALL);
    } finally {
      jest.useRealTimers();
    }
  });
});
