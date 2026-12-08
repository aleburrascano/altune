import { createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import type { SettingsPorts } from '@features/settings/ports/settingsPorts';

const SettingsPortsContext = createContext<SettingsPorts | null>(null);

interface SettingsProviderProps {
  ports: SettingsPorts;
  children: ReactNode;
}

export function SettingsProvider({ ports, children }: SettingsProviderProps) {
  return <SettingsPortsContext.Provider value={ports}>{children}</SettingsPortsContext.Provider>;
}

export function useSettingsPorts(): SettingsPorts {
  const ports = useContext(SettingsPortsContext);
  if (ports === null) throw new Error('useSettingsPorts needs a SettingsProvider above it');
  return ports;
}
