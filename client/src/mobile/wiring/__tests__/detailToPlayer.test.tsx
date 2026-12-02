import type { ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { makeIdlePlayback } from '@testing/factories';
import { TestPlaybackProvider } from '@testing/fakes/player/TestPlaybackProvider';
import { detailPlayer } from '@/mobile/wiring/bridges/detailToPlayer';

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

describe('the detail bridge to the player', () => {
  it('lets detail play and pause through the player', () => {
    const playback = makeIdlePlayback({ status: 'playing', track: TRACK });

    const { result } = renderHook(() => detailPlayer.usePlayback(), {
      wrapper: wrapperFor(playback),
    });
    void result.current.play(TRACK);
    result.current.pause();

    expect(result.current.status).toBe('playing');
    expect(playback.play).toHaveBeenCalledWith(TRACK);
    expect(playback.pause).toHaveBeenCalledTimes(1);
  });

  it('lets detail start a queue on the player', () => {
    const playback = makeIdlePlayback();

    const { result } = renderHook(() => detailPlayer.useQueuePlayback(), {
      wrapper: wrapperFor(playback),
    });
    act(() => {
      result.current.playTrack(TRACK);
    });

    expect(playback.startQueue).toHaveBeenCalledWith([TRACK], 0);
  });
});
