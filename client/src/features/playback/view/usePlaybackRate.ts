import { useStore } from 'zustand';

import { usePlayback } from '@features/playback/view/usePlayback';
import type { ActionSheetOption } from '@shared/ui';

import { PLAYBACK_RATES } from '@features/playback/core/playbackRateStore';
import { usePlayerStores } from '@features/playback/view/PlayerProvider';

function rateLabel(rate: number): string {
  return `${String(rate)}×`;
}

export interface SpeedOptions {
  valueLabel: string;
  options: readonly ActionSheetOption[];
}

export function useSpeedOptions(): SpeedOptions {
  const { setRate: applyRate } = usePlayback();
  const rateStore = usePlayerStores().rate;
  const rate = useStore(rateStore, (s) => s.rate);
  const setStoredRate = useStore(rateStore, (s) => s.setRate);

  const options: ActionSheetOption[] = PLAYBACK_RATES.map((r) => ({
    label: r === rate ? `${rateLabel(r)}  ✓` : rateLabel(r),
    testID: `player-rate-${r}`,
    onPress: () => {
      setStoredRate(r);
      applyRate(r);
    },
  }));

  return { valueLabel: rateLabel(rate), options };
}
