import type { Telemetry } from '@shared/telemetry';
import {
  createPlaybackErrorStore,
  type PlaybackErrorStore,
} from '@features/player/core/playbackErrorStore';
import { createPlaybackHealth, type PlaybackHealth } from '@features/player/core/playbackHealth';
import {
  createPlaybackRateStore,
  type PlaybackRateStore,
} from '@features/player/core/playbackRateStore';
import {
  createPlaybackVolumeStore,
  type PlaybackVolumeStore,
} from '@features/player/core/playbackVolume';
import { createSleepTimerStore, type SleepTimerStore } from '@features/player/core/sleepTimerStore';

export interface PlayerStores {
  error: PlaybackErrorStore;
  rate: PlaybackRateStore;
  sleep: SleepTimerStore;
  volume: PlaybackVolumeStore;
  health: PlaybackHealth;
}

export function createPlayerStores(
  telemetry: Pick<Telemetry, 'recordEvent' | 'onBackground'>,
): PlayerStores {
  return {
    error: createPlaybackErrorStore(),
    rate: createPlaybackRateStore(),
    sleep: createSleepTimerStore(),
    volume: createPlaybackVolumeStore(),
    health: createPlaybackHealth(telemetry),
  };
}
