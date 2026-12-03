import type { ComponentType, ReactNode } from 'react';

import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';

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

function selectPlaybackProvider(): ProviderComponent {
  if (playsThroughTrackPlayer) {
    const loaded: unknown = require('@features/player/view/TrackPlayerPlaybackProvider');
    return providerExport(loaded, 'TrackPlayerPlaybackProvider');
  }
  const loaded: unknown = require('@features/player/view/ExpoGoPlaybackProvider');
  return providerExport(loaded, 'ExpoGoPlaybackProvider');
}

export const PlaybackProvider = selectPlaybackProvider();
