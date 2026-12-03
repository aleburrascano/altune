import type { ComponentType, ReactNode } from 'react';

import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';

type ProviderComponent = ComponentType<{ children: ReactNode }>;

function selectPlaybackProvider(): ProviderComponent {
  if (playsThroughTrackPlayer)
    return require('@features/player/view/TrackPlayerPlaybackProvider').TrackPlayerPlaybackProvider;
  return require('@features/player/view/ExpoGoPlaybackProvider').ExpoGoPlaybackProvider;
}

export const PlaybackProvider = selectPlaybackProvider();
