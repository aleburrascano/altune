import { createContext, use, type ReactNode } from 'react';

import type { Device } from '@shared/device';

const DeviceContext = createContext<Device | null>(null);

interface DeviceProviderProps {
  device: Device;
  children: ReactNode;
}

export function DeviceProvider({ device, children }: DeviceProviderProps) {
  return <DeviceContext.Provider value={device}>{children}</DeviceContext.Provider>;
}

export function useDevice(): Device {
  const device = use(DeviceContext);
  if (device === null) {
    throw new Error('useDevice needs a DeviceProvider above it');
  }
  return device;
}
