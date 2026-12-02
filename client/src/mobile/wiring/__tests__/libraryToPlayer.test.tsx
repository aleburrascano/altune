import type { ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { makeIdlePlayback } from '@testing/factories';
import { TestPlaybackProvider } from '@testing/fakes/player/TestPlaybackProvider';
import { libraryPlayer } from '@/mobile/wiring/bridges/libraryToPlayer';

const TRACK: PlaybackTrack = {
  source: { kind: 'library', trackId: asTrackId('t1') },
  title: 'Title',
  artist: 'Artist',
  artworkUrl: null,
};

function wrapperFor(playback: ReturnType<typeof makeIdlePlayback>) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <TestPlaybackProvider value={playback}>{children}</TestPlaybackProvider>;
  };
}

describe('the library bridge to the player', () => {
  it('hands library the playback state the player holds', () => {
    const playback = makeIdlePlayback({ status: 'playing', track: TRACK });

    const { result } = renderHook(() => libraryPlayer.usePlayback(), {
      wrapper: wrapperFor(playback),
    });

    expect(result.current.status).toBe('playing');
    expect(result.current.track).toEqual(TRACK);
  });

  it('lets library start a queue on the player', () => {
    const playback = makeIdlePlayback();

    const { result } = renderHook(() => libraryPlayer.useQueuePlayback(), {
      wrapper: wrapperFor(playback),
    });
    act(() => {
      result.current.playTrack(TRACK);
    });

    expect(playback.startQueue).toHaveBeenCalledWith([TRACK], 0);
  });
});
