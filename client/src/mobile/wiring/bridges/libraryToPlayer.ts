import type { LibraryPlayer } from '@features/library';
import { usePlayback } from '@features/player';
import { useQueuePlayback } from '@shared/playback';

function useLibraryQueue() {
  return useQueuePlayback(usePlayback());
}

export const libraryPlayer: LibraryPlayer = {
  usePlayback,
  useQueuePlayback: useLibraryQueue,
};
