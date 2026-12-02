import type { DetailPlayer } from '@features/detail';
import type { DiscoveryPlayer } from '@features/discovery';
import type { LibraryPlayer } from '@features/library';
import { makeIdlePlayback } from '@testing/factories';

type Playback = ReturnType<typeof makeIdlePlayback>;

export function testLibraryPlayer(playback: Playback = makeIdlePlayback()): LibraryPlayer {
  return { usePlayback: () => playback };
}

export function testDetailPlayer(playback: Playback = makeIdlePlayback()): DetailPlayer {
  return { usePlayback: () => playback };
}

export function testPlayers(playback: Playback = makeIdlePlayback()) {
  return {
    library: testLibraryPlayer(playback),
    detail: testDetailPlayer(playback),
    discovery: testDiscoveryPlayer(playback),
  };
}

export function testDiscoveryPlayer(playback: Playback = makeIdlePlayback()): DiscoveryPlayer {
  return { usePlayback: () => playback };
}
