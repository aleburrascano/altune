import { createContext, use, type ReactNode } from 'react';

import type { AppStateHub } from '@shared/lifecycle/view/appState';

const AppStateContext = createContext<AppStateHub | null>(null);

interface AppStateProviderProps {
  hub: AppStateHub;
  children: ReactNode;
}

export function AppStateProvider({ hub, children }: AppStateProviderProps) {
  return <AppStateContext.Provider value={hub}>{children}</AppStateContext.Provider>;
}

export function useAppStateHub(): AppStateHub {
  const hub = use(AppStateContext);
  if (hub === null) {
    throw new Error('useAppStateHub needs an AppStateProvider above it');
  }
  return hub;
}
