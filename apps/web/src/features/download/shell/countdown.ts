import { msToNextSecond } from '@features/download/core/retry';
import type { DownloadsState } from '@features/download/core/shownDownloads';
import { refusalsOf } from '@features/download/core/shownDownloads';
import type { Scheduler } from '@features/download/ports/downloadPorts';
import { startLifetime } from '@shared/lifetime';

export interface CountdownDeps {
  readonly scheduler: Scheduler;
  readonly onSecond: () => void;
}

export interface Countdown {
  readonly follow: (shown: DownloadsState) => void;
}

export function createCountdown({ scheduler, onSecond }: CountdownDeps): Countdown {
  const life = startLifetime<'second'>(scheduler);

  return {
    follow: ({ items, now }) => {
      const waits = refusalsOf(items)
        .map((refusal) => msToNextSecond(refusal, now))
        .filter((ms) => ms !== null);
      if (waits.length === 0) life.stop('second');
      else life.after('second', Math.min(...waits), onSecond);
    },
  };
}
