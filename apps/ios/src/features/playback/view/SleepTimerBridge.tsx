import { useEffect, useEffectEvent, type ReactElement } from 'react';
import { useStore } from 'zustand';

import { usePlayback } from '@features/playback/view/usePlayback';

import { useAppStateChange } from '@shared/lifecycle';
import { usePlayerStores } from '@features/playback/view/PlayerProvider';
import { monotonicNow as defaultMonotonicNow } from '@shared/timing';

const MAX_SLEEP_CHECK_MS = 60_000;

interface SleepTimerBridgeProps {
  monotonicNow?: () => number;
}

export function SleepTimerBridge({
  monotonicNow = defaultMonotonicNow,
}: SleepTimerBridgeProps = {}): ReactElement | null {
  const sleep = usePlayerStores().sleep;
  const monoDeadline = useStore(sleep, (s) => s.monoDeadline);
  const cancel = useStore(sleep, (s) => s.cancel);
  const { pause } = usePlayback();

  function fire(): void {
    pause();
    cancel();
  }
  const fireFromTimer = useEffectEvent(fire);

  useEffect(() => {
    if (monoDeadline === null) return;

    let timeout: ReturnType<typeof setTimeout> | undefined;
    function check(deadline: number): void {
      const remaining = deadline - monotonicNow();
      if (remaining <= 0) {
        fireFromTimer();
        return;
      }
      timeout = setTimeout(() => check(deadline), Math.min(remaining, MAX_SLEEP_CHECK_MS));
    }
    check(monoDeadline);
    return () => clearTimeout(timeout);
  }, [monoDeadline, monotonicNow]);

  useAppStateChange((next) => {
    if (monoDeadline !== null && next === 'active' && monotonicNow() >= monoDeadline) fire();
  });

  return null;
}
