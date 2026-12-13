import type { NowPlaying } from '@features/library/ports/libraryPorts';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { useSyncExternalStore } from 'react';

export function useNowPlaying(): NowPlaying {
  const { nowPlaying } = useLibraryPorts().playback;
  return useSyncExternalStore(nowPlaying.subscribe, nowPlaying.getSnapshot);
}
