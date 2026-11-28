import { installPlaybackPort, installPlayerStores } from '@features/player/core/playerRuntime';
import type { PlayerStores } from '@features/player/core/playerStores';
import type { PlaybackPort } from '@features/player/ports/ports';

interface StartPlaybackServiceDeps {
  port: PlaybackPort;
  stores: PlayerStores;
  playsThroughTrackPlayer: boolean;
  registerPlaybackService: () => void;
}

export function createStartPlaybackService(deps: StartPlaybackServiceDeps): () => void {
  return () => {
    installPlaybackPort(deps.port);
    installPlayerStores(deps.stores);
    if (!deps.playsThroughTrackPlayer) return;
    deps.registerPlaybackService();
  };
}
