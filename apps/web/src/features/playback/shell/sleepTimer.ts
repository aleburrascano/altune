import {
  hasElapsed,
  minutesLeft,
  nextCheckMs,
  sleepEndsAt,
} from '@features/playback/core/sleepTimer';
import type { Scheduler } from '@shared/lifetime';
import { startLifetime } from '@shared/lifetime';

export interface SleepTimer {
  start(minutes: number): void;
  cancel(): void;
  minutesLeft(): number | null;
}

export interface SleepTimerDeps {
  readonly now: () => number;
  readonly scheduler?: Scheduler | undefined;
  readonly onChange: () => void;
  readonly onElapsed: () => void;
}

export function createSleepTimer({
  now,
  scheduler,
  onChange,
  onElapsed,
}: SleepTimerDeps): SleepTimer {
  const life = startLifetime<'check'>(scheduler);
  let endsAt: number | null = null;

  function check(): void {
    if (endsAt === null) return;
    if (hasElapsed(endsAt, now())) {
      endsAt = null;
      onElapsed();
      onChange();
      return;
    }
    onChange();
    life.after('check', nextCheckMs(endsAt, now()), check);
  }

  return {
    start: (minutes) => {
      life.end();
      endsAt = sleepEndsAt(now(), minutes);
      check();
    },
    cancel: () => {
      life.end();
      if (endsAt === null) return;
      endsAt = null;
      onChange();
    },
    minutesLeft: () => (endsAt === null ? null : minutesLeft(endsAt, now())),
  };
}
