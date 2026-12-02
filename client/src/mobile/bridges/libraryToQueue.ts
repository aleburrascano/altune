import type { LibraryQueue } from '@features/library';
import { usePlayback } from '@features/player';
import { useQueuePlayback } from '@features/queue';

function useLibraryQueue() {
  return useQueuePlayback(usePlayback());
}

export const libraryQueue: LibraryQueue = { useQueuePlayback: useLibraryQueue };
