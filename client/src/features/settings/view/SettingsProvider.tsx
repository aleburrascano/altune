import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { AccountDangerAction } from '@features/settings/view/DangerZoneCard';
import type { SettingsDownloads } from '@features/settings/core/downloadsStore';
import type { ClearHistoryMutation, SettingsPort } from '@features/settings/ports/ports';

export interface SettingsAccount {
  email: string;
  signOut: AccountDangerAction;
}

interface SettingsDeps {
  port: SettingsPort;
  clearHistory: ClearHistoryMutation;
  downloads: SettingsDownloads;
  account: SettingsAccount;
}

const SettingsContext = createContext<SettingsDeps | null>(null);

interface SettingsProviderProps extends SettingsDeps {
  children: ReactNode;
}

export function SettingsProvider({
  port,
  clearHistory,
  downloads,
  account,
  children,
}: SettingsProviderProps): ReactElement {
  const deps = { port, clearHistory, downloads, account };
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

export function useClearHistoryPort(): ClearHistoryMutation {
  return useSettingsDeps().clearHistory;
}

export function useSettingsDownloads(): SettingsDownloads {
  return useSettingsDeps().downloads;
}

export function useSettingsAccount(): SettingsAccount {
  return useSettingsDeps().account;
}
