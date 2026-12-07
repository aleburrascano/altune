import type { Scheduler } from '@features/download/ports/downloadPorts';

export function createBrowserScheduler(): Scheduler {
  return {
    after: (ms, run) => {
      const handle = setTimeout(run, ms);
      return () => {
        clearTimeout(handle);
      };
    },
  };
}
