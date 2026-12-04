import type { ComponentType, ReactNode } from 'react';

import type { Device } from '@shared/device';
import { playsThroughTrackPlayer } from '@features/playback/core/playsThroughTrackPlayer';

type ProviderComponent = ComponentType<{ children: ReactNode }>;

function isProviderComponent(value: unknown): value is ProviderComponent {
  return typeof value === 'function';
}

function providerExport(loaded: unknown, name: string): ProviderComponent {
  const provider: unknown =
    typeof loaded === 'object' && loaded !== null ? Reflect.get(loaded, name) : undefined;
  if (isProviderComponent(provider)) return provider;
  throw new Error(`${name} is not a component`);
}

export function selectPlaybackProvider(device: Pick<Device, 'isExpoGoRuntime'>): ProviderComponent {
  if (playsThroughTrackPlayer(device)) {
    const loaded: unknown = require('@features/playback/view/TrackPlayerPlaybackProvider');
    return providerExport(loaded, 'TrackPlayerPlaybackProvider');
  }
  const loaded: unknown = require('@features/playback/view/ExpoGoPlaybackProvider');
  return providerExport(loaded, 'ExpoGoPlaybackProvider');
}
