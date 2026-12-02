import type { ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { QueueProvider } from '@features/queue';
import { testQueue } from '@testing/fakes/queue/testQueue';
import { makeIdlePlayback } from '@testing/factories';
import { playerQueue } from '@/mobile/wiring/bridges/playerToQueue';

const FIRST: PlaybackTrack = {
  source: { kind: 'library', trackId: asTrackId('t1') },
  title: 'First',
  artist: 'Artist',
  artworkUrl: null,
};

const SECOND: PlaybackTrack = { ...FIRST, source: { kind: 'library', trackId: asTrackId('t2') } };

beforeEach(() => {
  testQueue.getState().clearQueue();
});

interface WrapperProps {
  children: ReactNode;
}

function Wrapper({ children }: WrapperProps) {
  return <QueueProvider store={testQueue}>{children}</QueueProvider>;
}

describe('the player bridge to the queue', () => {
  it('hands the player the queue store the app built', () => {
    testQueue.getState().loadQueue([FIRST, SECOND], 1, null);

    expect(playerQueue(testQueue).store.getState().currentTrack()).toEqual(SECOND);
  });

  it('lets the player skip to the next queued track through the player transport', () => {
    const playback = makeIdlePlayback();

    const { result } = renderHook(() => playerQueue(testQueue).useQueuePlayback(playback), {
      wrapper: Wrapper,
    });
    act(() => {
      result.current.skipToNext();
    });

    expect(playback.skipNext).toHaveBeenCalledTimes(1);
  });
});
