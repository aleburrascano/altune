import type { ComponentType, ReactNode } from 'react';

import type { Device } from '@shared/device';
import { WebPlaybackProvider } from '@features/playback/view/WebPlaybackProvider';

interface ProviderProps {
  children: ReactNode;
}

export function selectPlaybackProvider(
  _device: Pick<Device, 'isExpoGoRuntime'>,
): ComponentType<ProviderProps> {
  return WebPlaybackProvider;
}
