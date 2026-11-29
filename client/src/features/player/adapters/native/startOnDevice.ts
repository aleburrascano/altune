import { playbackHttp } from '@features/player/adapters/http/playbackHttp';
import { registerPlaybackService } from '@features/player/adapters/native/registerPlaybackService';
import { createStartPlaybackService } from '@features/player/adapters/native/startPlaybackService';
import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';
import type { PlayerStores } from '@features/player/core/playerStores';
import type { PinnedAudio } from '@features/player/ports/ports';

export function startPlaybackService(stores: PlayerStores, pinned: PinnedAudio): void {
  createStartPlaybackService({
    port: { ...playbackHttp, ...pinned },
    stores,
    playsThroughTrackPlayer,
    registerPlaybackService,
  })();
}
