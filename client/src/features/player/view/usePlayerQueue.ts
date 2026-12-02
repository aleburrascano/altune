import type { PlayerQueueStore } from '@features/player/core/queueTypes';
import type { PlaybackControls, PlayerQueueControls } from '@features/player/ports/ports';
import { usePlayerQueue } from '@features/player/view/PlayerProvider';

export function useQueueStore<T>(selector: (state: PlayerQueueStore) => T): T {
  return usePlayerQueue().store(selector);
}

export function useQueuePlayback(transport: PlaybackControls): PlayerQueueControls {
  return usePlayerQueue().useQueuePlayback(transport);
}
