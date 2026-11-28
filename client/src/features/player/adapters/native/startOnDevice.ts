import { playbackHttp } from '@features/player/adapters/http/playbackHttp';
import { registerPlaybackService } from '@features/player/adapters/native/registerPlaybackService';
import { createStartPlaybackService } from '@features/player/adapters/native/startPlaybackService';
import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';
import type { PlayerStores } from '@features/player/core/playerStores';

export function startPlaybackService(stores: PlayerStores): void {
  createStartPlaybackService({
    port: playbackHttp,
    stores,
    playsThroughTrackPlayer,
    registerPlaybackService,
  })();
}
