import type { ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { QueueProvider } from '@features/queue';
import { testQueue } from '@testing/fakes/queue/testQueue';
import { makeIdlePlayback } from '@testing/factories';
import { TestPlaybackProvider } from '@testing/fakes/player/TestPlaybackProvider';
import { libraryQueue } from '@/mobile/wiring/bridges/libraryToQueue';

const TRACK: PlaybackTrack = {
  source: { kind: 'library', trackId: asTrackId('t1') },
  title: 'Title',
  artist: 'Artist',
  artworkUrl: null,
};

beforeEach(() => {
  testQueue.getState().clearQueue();
});

function wrapperFor(playback: ReturnType<typeof makeIdlePlayback>) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <TestPlaybackProvider value={playback}>
        <QueueProvider store={testQueue}>{children}</QueueProvider>
      </TestPlaybackProvider>
    );
  };
}

describe('the library bridge to the queue', () => {
  it('lets library start a queue on the player', () => {
    const playback = makeIdlePlayback();

    const { result } = renderHook(() => libraryQueue.useQueuePlayback(), {
      wrapper: wrapperFor(playback),
    });
    act(() => {
      result.current.playFromList([TRACK], 0, null);
    });

    expect(playback.startQueue).toHaveBeenCalledWith([TRACK], 0);
  });

  it('keeps the tracks library started in the queue store', () => {
    const playback = makeIdlePlayback();

    const { result } = renderHook(() => libraryQueue.useQueuePlayback(), {
      wrapper: wrapperFor(playback),
    });
    act(() => {
      result.current.playFromList([TRACK], 0, { kind: 'library' });
    });

    expect(testQueue.getState().currentTrack()).toEqual(TRACK);
  });
});
