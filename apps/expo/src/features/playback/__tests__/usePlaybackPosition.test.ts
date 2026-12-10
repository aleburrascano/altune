import { testQueue as useQueueStore } from '@testing/fakes/playback/testQueue';
import { act, renderHook as renderHookBare } from '@testing-library/react-native';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';

import type { PlaybackTrack } from '@shared/catalog';

import { usePlaybackPosition } from '@features/playback/view/usePlaybackPosition';
import {
  driveAppState,
  type AppStateDriver,
} from '@testing/fakes/lifecycle/inMemoryAppStateSource';

import { withNativePlayback } from '@features/playback/__tests__/fakes';

const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

const RESUME_POSITION_MS = 42_000;
const NATIVE_POSITION_MS = 43_000;
const FROZEN_POSITION_MS = 10_000;
const TRACK_DURATION_MS = 200_000;
const NATIVE_DURATION_MS = 180_000;

function renderHook<T>(callback: () => T) {
  return renderHookBare(callback, { wrapper: withNativePlayback });
}

let app: AppStateDriver;

function setForeground(foreground: boolean): void {
  act(() => app.change(foreground ? 'active' : 'background'));
}

const track: PlaybackTrack = {
  source: { kind: 'preview', previewUrl: 'https://cdn.example/1.mp3' },
  title: 'Track 1',
  artist: 'An Artist',
  artworkUrl: null,
  durationSeconds: 200,
};

beforeEach(() => {
  __player.reset();
  app = driveAppState();
  useQueueStore.getState().setResumePosition(0);
});

describe('usePlaybackPosition', () => {
  it('shows the resume point until native progress starts, then clears it', () => {
    act(() => useQueueStore.getState().setResumePosition(RESUME_POSITION_MS));
    const { result, rerender } = renderHook(() => usePlaybackPosition(track));
    expect(result.current.positionMs).toBe(RESUME_POSITION_MS);
    expect(result.current.livePositionMs).toBe(0);

    __player.setProgress({ position: 43 });
    rerender({});

    expect(result.current.positionMs).toBe(NATIVE_POSITION_MS);
    expect(useQueueStore.getState().resumePositionMs).toBe(0);
  });

  it('freezes the last foreground position while backgrounded', () => {
    __player.setProgress({ position: 10 });
    const { result, rerender } = renderHook(() => usePlaybackPosition(track));

    setForeground(false);
    __player.setProgress({ position: 0 });
    rerender({});

    expect(result.current.positionMs).toBe(FROZEN_POSITION_MS);
    expect(result.current.livePositionMs).toBe(0);

    setForeground(true);
    expect(result.current.positionMs).toBe(0);
  });

  it('prefers native duration and falls back to track metadata', () => {
    const { result, rerender } = renderHook(() => usePlaybackPosition(track));
    expect(result.current.durationMs).toBe(TRACK_DURATION_MS);

    __player.setProgress({ duration: 180 });
    rerender({});
    expect(result.current.durationMs).toBe(NATIVE_DURATION_MS);
  });
});
