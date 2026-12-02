import type { Offline } from '@features/offline';
import type { PinnedAudio } from '@features/player';

export function playerPinnedAudio(offline: Offline): PinnedAudio {
  return {
    pinnedUri: (trackId, expectedVersion) => offline.resolvePinnedUri(trackId, expectedVersion),
  };
}
