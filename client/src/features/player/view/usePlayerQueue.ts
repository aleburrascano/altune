import type { QueueStore } from '@shared/catalog';
import { playerQueue } from '@features/player/core/playerRuntime';
import type { PlaybackControls, PlayerQueueControls } from '@features/player/ports/ports';

export function useQueueStore<T>(selector: (state: QueueStore) => T): T {
  return playerQueue().store(selector);
}

export function useQueuePlayback(transport: PlaybackControls): PlayerQueueControls {
  return playerQueue().useQueuePlayback(transport);
}
