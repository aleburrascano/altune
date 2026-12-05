import { useEffect, useState } from 'react';
import { useStore } from 'zustand';

import { wallNow } from '@shared/timing';
import type { ActionSheetOption } from '@shared/ui';
import { usePlayerStores } from '@features/playback/view/PlayerProvider';

const MS_PER_MINUTE = 60_000;
const CLOCK_TICK_MS = 1000;

function minutesRemaining(endsAt: number | null, now: number): number {
  if (endsAt === null) return 0;
  return Math.max(0, Math.ceil((endsAt - now) / MS_PER_MINUTE));
}

const QUARTER_HOUR_MIN = 15;
const HALF_HOUR_MIN = 30;
const THREE_QUARTER_HOUR_MIN = 45;
const HOUR_MIN = 60;
const SLEEP_OPTIONS_MIN = [QUARTER_HOUR_MIN, HALF_HOUR_MIN, THREE_QUARTER_HOUR_MIN, HOUR_MIN];

export interface SleepOptions {
  valueLabel: string;
  subtitle: string | undefined;
  options: readonly ActionSheetOption[];
}

function useNow(endsAt: number | null): number {
  const [now, setNow] = useState(wallNow);
  useEffect(() => {
    if (endsAt === null) return undefined;
    function tick(): void {
      setNow(wallNow());
    }
    const raf = requestAnimationFrame(tick);
    const id = setInterval(tick, CLOCK_TICK_MS);
    return () => {
      cancelAnimationFrame(raf);
      clearInterval(id);
    };
  }, [endsAt]);
  return now;
}

export function useSleepOptions(): SleepOptions {
  const sleep = usePlayerStores().sleep;
  const endsAt = useStore(sleep, (s) => s.endsAt);
  const startSleep = useStore(sleep, (s) => s.start);
  const cancelSleep = useStore(sleep, (s) => s.cancel);
  const now = useNow(endsAt);

  const remaining = minutesRemaining(endsAt, now);

  const options: ActionSheetOption[] = [
    ...SLEEP_OPTIONS_MIN.map((m) => ({
      label: `${m} minutes`,
      testID: `player-sleep-${m}`,
      onPress: () => startSleep(m),
    })),
    ...(endsAt !== null
      ? [
          {
            label: 'Turn off sleep timer',
            tone: 'danger' as const,
            testID: 'player-sleep-off',
            onPress: cancelSleep,
          },
        ]
      : Array.of<ActionSheetOption>()),
  ];

  if (endsAt === null) return { valueLabel: 'Off', subtitle: undefined, options };
  return {
    valueLabel: `${remaining} min left`,
    subtitle: `Pausing in ${remaining} min`,
    options,
  };
}
