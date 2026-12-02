import type { ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { QueueProvider, useQueueStore } from '@features/queue';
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
  useQueueStore.getState().clearQueue();
});

interface WrapperProps {
  children: ReactNode;
}

function Wrapper({ children }: WrapperProps) {
  return <QueueProvider store={useQueueStore}>{children}</QueueProvider>;
}

describe('the player bridge to the queue', () => {
  it('hands the player the queue store the queue module holds', () => {
    useQueueStore.getState().loadQueue([FIRST, SECOND], 1, null);

    expect(playerQueue.store.getState().currentTrack()).toEqual(SECOND);
  });

  it('lets the player skip to the next queued track through the player transport', () => {
    const playback = makeIdlePlayback();

    const { result } = renderHook(() => playerQueue.useQueuePlayback(playback), {
      wrapper: Wrapper,
    });
    act(() => {
      result.current.skipToNext();
    });

    expect(playback.skipNext).toHaveBeenCalledTimes(1);
  });
});
