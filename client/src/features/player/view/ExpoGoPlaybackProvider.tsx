import { useMemo, type ReactNode } from 'react';

import { PlaybackContext } from '@features/player/view/usePlayback';
import { usePlayerQueue } from '@features/player/view/PlayerProvider';
import type { PlaybackContextValue } from '@features/player/ports/ports';
import { warn } from '@shared/log';

function warnControlSkipped(control: string): void {
  if (!__DEV__) return;
  warn(
    `[playback] ${control}() skipped: audio is disabled in Expo Go — use a dev build (expo-dev-client) to test playback`,
  );
}

export function ExpoGoPlaybackProvider({ children }: { children: ReactNode }) {
  const queue = usePlayerQueue().store;
  const value: PlaybackContextValue = useMemo(
    () => ({
      status: 'idle',
      track: null,
      positionMs: 0,
      durationMs: 0,
      errorMessage: null,
      errorKind: null,
      play: async () => warnControlSkipped('play'),
      startQueue: async () => warnControlSkipped('startQueue'),
      reorderUpcoming: async () => warnControlSkipped('reorderUpcoming'),
      appendToQueue: async () => warnControlSkipped('appendToQueue'),
      insertNext: async () => warnControlSkipped('insertNext'),
      skipToQueueIndex: async () => warnControlSkipped('skipToQueueIndex'),
      skipNext: async () => {
        queue.getState().skipToNext();
      },
      skipPrevious: async () => {
        queue.getState().skipToPrevious();
      },
      removeQueueIndex: async () => warnControlSkipped('removeQueueIndex'),
      pause: () => warnControlSkipped('pause'),
      resume: () => warnControlSkipped('resume'),
      seekTo: () => warnControlSkipped('seekTo'),
      setRate: () => warnControlSkipped('setRate'),
      stop: () => warnControlSkipped('stop'),
      retry: () => warnControlSkipped('retry'),
    }),
    [queue],
  );

  return <PlaybackContext.Provider value={value}>{children}</PlaybackContext.Provider>;
}
