import {
  hasElapsed,
  minutesLeft,
  nextCheckMs,
  sleepEndsAt,
} from '@features/playback/core/sleepTimer';
import type { Timers } from '@features/playback/ports/playbackPorts';

export interface SleepTimer {
  start(minutes: number): void;
  cancel(): void;
  minutesLeft(): number | null;
}

export interface SleepTimerDeps {
  readonly now: () => number;
  readonly timers: Timers;
  readonly onChange: () => void;
  readonly onElapsed: () => void;
}

export function createSleepTimer({ now, timers, onChange, onElapsed }: SleepTimerDeps): SleepTimer {
  let endsAt: number | null = null;
  let stopWaiting: (() => void) | null = null;

  function clearWait(): void {
    stopWaiting?.();
    stopWaiting = null;
  }

  function check(): void {
    stopWaiting = null;
    if (endsAt === null) return;
    if (hasElapsed(endsAt, now())) {
      endsAt = null;
      onElapsed();
      onChange();
      return;
    }
    onChange();
    stopWaiting = timers.after(nextCheckMs(endsAt, now()), check);
  }

  return {
    start: (minutes) => {
      clearWait();
      endsAt = sleepEndsAt(now(), minutes);
      check();
    },
    cancel: () => {
      clearWait();
      if (endsAt === null) return;
      endsAt = null;
      onChange();
    },
    minutesLeft: () => (endsAt === null ? null : minutesLeft(endsAt, now())),
  };
}
