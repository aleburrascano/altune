import type { DevicePrefs } from '@shared/devicePrefs/core/prefs';
import type { DevicePrefsStore } from '@shared/devicePrefs/ports/devicePorts';
import type { ReactNode } from 'react';
import { createContext, useContext, useSyncExternalStore } from 'react';

const DevicePrefsContext = createContext<DevicePrefsStore | null>(null);

interface DevicePrefsProviderProps {
  store: DevicePrefsStore;
  children: ReactNode;
}

export function DevicePrefsProvider({ store, children }: DevicePrefsProviderProps) {
  return <DevicePrefsContext.Provider value={store}>{children}</DevicePrefsContext.Provider>;
}

export function useDevicePrefsStore(): DevicePrefsStore {
  const store = useContext(DevicePrefsContext);
  if (store === null) throw new Error('useDevicePrefs needs a DevicePrefsProvider above it');
  return store;
}

export function useDevicePrefs(): DevicePrefs {
  const store = useDevicePrefsStore();
  return useSyncExternalStore(store.subscribe, store.getSnapshot);
}
