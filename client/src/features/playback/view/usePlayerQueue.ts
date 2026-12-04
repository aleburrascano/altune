import { useSyncExternalStore } from 'react';

import type { PlayerQueueStore } from '@features/playback/core/queueTypes';
import type { PlaybackControls, PlayerQueueControls } from '@features/playback/ports/ports';
import { usePlayerQueue } from '@features/playback/view/PlayerProvider';

export function useQueueStore<T>(selector: (state: PlayerQueueStore) => T): T {
  const { store } = usePlayerQueue();
  function snapshot(): T {
    return selector(store.getState());
  }
  return useSyncExternalStore((notify) => store.subscribe(notify), snapshot, snapshot);
}

export function useQueuePlayback(transport: PlaybackControls): PlayerQueueControls {
  const {
    startQueue,
    skipToQueueIndex,
    reorderUpcoming,
    appendToQueue,
    insertNext,
    skipNext,
    skipPrevious,
    removeQueueIndex,
  } = transport;
  return usePlayerQueue().controlsOn({
    startQueue,
    skipToQueueIndex,
    reorderUpcoming,
    appendToQueue,
    insertNext,
    skipNext,
    skipPrevious,
    removeQueueIndex,
  });
}
