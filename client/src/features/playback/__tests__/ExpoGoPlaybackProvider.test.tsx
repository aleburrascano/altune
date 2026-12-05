import React from 'react';
import { readGlobal, setGlobal } from '@testing/typedDoubles';
import { act, renderHook } from '@testing-library/react-native';
import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { usePlayback } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';
import { ExpoGoPlaybackProvider } from '@features/playback/view/ExpoGoPlaybackProvider';
import { playerContext } from '@features/playback/__tests__/fakes';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';

function buildTrack(): PlaybackTrack {
  return {
    source: { kind: 'library', trackId: asTrackId('track-1') },
    title: 'Test Track',
    artist: 'Test Artist',
    artworkUrl: null,
  };
}

interface WrapperProps {
  children: React.ReactNode;
}

const SEEK_TARGET_MS = 1_000;
const PLAYBACK_RATE = 1.5;

function renderControls(): PlaybackContextValue {
  const Context = playerContext();
  function wrapper({ children }: WrapperProps) {
    return (
      <Context>
        <ExpoGoPlaybackProvider>{children}</ExpoGoPlaybackProvider>
      </Context>
    );
  }
  return renderHook(() => usePlayback(), { wrapper }).result.current;
}

type ControlCase = [string, (controls: PlaybackContextValue) => void | Promise<void>];

const CONTROLS_EXPO_GO_CANNOT_HONOUR: readonly ControlCase[] = [
  ['play', (c) => c.play(buildTrack())],
  ['startQueue', (c) => c.startQueue([buildTrack()], 0)],
  ['reorderUpcoming', (c) => c.reorderUpcoming([buildTrack()])],
  ['appendToQueue', (c) => c.appendToQueue(buildTrack())],
  ['insertNext', (c) => c.insertNext(buildTrack(), 0)],
  ['skipToQueueIndex', (c) => c.skipToQueueIndex(1)],
  ['removeQueueIndex', (c) => c.removeQueueIndex(1)],
  ['pause', (c) => c.pause()],
  ['resume', (c) => c.resume()],
  ['seekTo', (c) => c.seekTo(SEEK_TARGET_MS)],
  ['setRate', (c) => c.setRate(PLAYBACK_RATE)],
  ['stop', (c) => c.stop()],
  ['retry', (c) => c.retry()],
];

describe('ExpoGoPlaybackProvider', () => {
  let logs: RecordedLogs;

  beforeEach(() => {
    logs = recordLogs();
  });

  it.each(CONTROLS_EXPO_GO_CANNOT_HONOUR)(
    'warns in dev that %s was skipped, naming it and the dev-build fix',
    async (control, invoke) => {
      const controls = renderControls();

      await act(async () => {
        await invoke(controls);
      });

      expect(logs.warnings).toHaveLength(1);
      expect(logs.warnings).toContainEqual([
        expect.stringContaining(`${control}() skipped: audio is disabled in Expo Go`),
      ]);
      expect(logs.warnings).toContainEqual([expect.stringContaining('expo-dev-client')]);
    },
  );

  it('stays silent for skipNext, which really moves the queue', async () => {
    const controls = renderControls();

    await act(async () => {
      await controls.skipNext();
    });

    expect(logs.warnings).toEqual([]);
  });

  it('stays silent for skipPrevious, which really moves the queue', async () => {
    const controls = renderControls();

    await act(async () => {
      await controls.skipPrevious();
    });

    expect(logs.warnings).toEqual([]);
  });

  it('stays silent in a production build, where __DEV__ is false', async () => {
    const wasDev = readGlobal('__DEV__');
    setGlobal('__DEV__', false);
    try {
      const controls = renderControls();

      await act(async () => {
        await controls.startQueue([buildTrack()], 0);
      });

      expect(logs.warnings).toEqual([]);
    } finally {
      setGlobal('__DEV__', wasDev);
    }
  });
});
