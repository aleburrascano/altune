import type { Telemetry } from '@shared/telemetry';
import {
  createPlaybackErrorStore,
  type PlaybackErrorStore,
} from '@features/playback/core/playbackErrorStore';
import { createPlaybackHealth, type PlaybackHealth } from '@features/playback/core/playbackHealth';
import {
  createPlaybackRateStore,
  type PlaybackRateStore,
} from '@features/playback/core/playbackRateStore';
import {
  createPlaybackVolumeStore,
  type PlaybackVolumeStore,
} from '@features/playback/core/playbackVolume';
import {
  createSleepTimerStore,
  type SleepTimerStore,
} from '@features/playback/core/sleepTimerStore';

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
