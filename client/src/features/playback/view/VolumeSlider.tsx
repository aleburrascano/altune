import type { ChangeEvent, ReactElement } from 'react';
import { useStore } from 'zustand';

import { useWideWebLayout, useTheme } from '@shared/ui';
import { toVolume, type PlaybackVolumeStore } from '@features/playback/core/playbackVolume';
import { usePlayerStores } from '@features/playback/view/PlayerProvider';

const VOLUME_RANGE = { min: 0, max: 1, step: 0.01 };
const VOLUME_WIDTH_PX = 120;

function setVolumeFromEvent(
  store: PlaybackVolumeStore,
  event: ChangeEvent<HTMLInputElement>,
): void {
  store.getState().setVolume(toVolume(Number(event.currentTarget.value)));
}

function useVolumeProps() {
  const theme = useTheme();
  const store = usePlayerStores().volume;
  const volume = useStore(store, (s) => s.volume);
  return {
    ...VOLUME_RANGE,
    value: volume,
    onChange: (event: ChangeEvent<HTMLInputElement>) => {
      setVolumeFromEvent(store, event);
    },
    style: { width: VOLUME_WIDTH_PX, accentColor: theme.color.accent },
  };
}

function VolumeInput(): ReactElement {
  const props = useVolumeProps();
  return <input type="range" aria-label="Volume" {...props} />;
}

export function VolumeSlider(): ReactElement | null {
  const isWide = useWideWebLayout();
  return isWide ? <VolumeInput /> : null;
}
