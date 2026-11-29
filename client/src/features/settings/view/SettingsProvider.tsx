import { createContext, use, useMemo } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { SettingsDownloads } from '@features/settings/core/downloadsStore';
import type { SettingsPort, UseClearHistory } from '@features/settings/ports/ports';

type SettingsDeps = {
  port: SettingsPort;
  clearHistory: UseClearHistory;
  downloads: SettingsDownloads;
};

const SettingsContext = createContext<SettingsDeps | null>(null);

interface SettingsProviderProps extends SettingsDeps {
  children: ReactNode;
}

export function SettingsProvider({
  port,
  clearHistory,
  downloads,
  children,
}: SettingsProviderProps): ReactElement {
  const deps = useMemo(() => ({ port, clearHistory, downloads }), [port, clearHistory, downloads]);
  return <SettingsContext.Provider value={deps}>{children}</SettingsContext.Provider>;
}

function useSettingsDeps(): SettingsDeps {
  const deps = use(SettingsContext);
  if (deps === null) throw new Error('no settings port provided: mount SettingsProvider');
  return deps;
}

export function useSettingsPort(): SettingsPort {
  return useSettingsDeps().port;
}

export function useClearHistoryPort(): UseClearHistory {
  return useSettingsDeps().clearHistory;
}

export function useSettingsDownloads(): SettingsDownloads {
  return useSettingsDeps().downloads;
}
