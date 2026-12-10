import type { Timers } from '@features/playback/ports/playbackPorts';

export function createBrowserTimers(): Timers {
  return {
    after: (delayMs, run) => {
      const handle = setTimeout(run, delayMs);
      return () => {
        clearTimeout(handle);
      };
    },
  };
}
