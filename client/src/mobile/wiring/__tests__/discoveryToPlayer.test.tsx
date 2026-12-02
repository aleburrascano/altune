import type { ReactNode } from 'react';
import { renderHook } from '@testing-library/react-native';

import type { PlaybackTrack } from '@shared/catalog';
import { makeIdlePlayback } from '@testing/factories';
import { TestPlaybackProvider } from '@testing/fakes/player/TestPlaybackProvider';
import { discoveryPlayer } from '@/mobile/wiring/bridges/discoveryToPlayer';

const TRACK: PlaybackTrack = {
  source: { kind: 'preview', previewUrl: 'https://cdn.example/p.mp3' },
  title: 'Title',
  artist: 'Artist',
  artworkUrl: null,
};

function wrapperFor(playback: ReturnType<typeof makeIdlePlayback>) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <TestPlaybackProvider value={playback}>{children}</TestPlaybackProvider>;
  };
}

describe('the discovery bridge to the player', () => {
  it('lets discovery play and pause a preview through the player', () => {
    const playback = makeIdlePlayback({ status: 'paused', track: TRACK });

    const { result } = renderHook(() => discoveryPlayer.usePlayback(), {
      wrapper: wrapperFor(playback),
    });
    void result.current.play(TRACK);
    result.current.pause();

    expect(result.current.track).toEqual(TRACK);
    expect(playback.play).toHaveBeenCalledWith(TRACK);
    expect(playback.pause).toHaveBeenCalledTimes(1);
  });
});
