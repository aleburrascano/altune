import type { DetailPlayer } from '@features/detail';
import { usePlayback } from '@features/player';
import { useQueuePlayback } from '@shared/playback';

function useDetailQueue() {
  return useQueuePlayback(usePlayback());
}

export const detailPlayer: DetailPlayer = {
  usePlayback,
  useQueuePlayback: useDetailQueue,
};
