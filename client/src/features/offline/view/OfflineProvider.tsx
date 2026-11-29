import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { Offline } from '@features/offline/ports/ports';

const OfflineContext = createContext<Offline | null>(null);

interface OfflineProviderProps {
  offline: Offline;
  children: ReactNode;
}

export function OfflineProvider({ offline, children }: OfflineProviderProps): ReactElement {
  return <OfflineContext.Provider value={offline}>{children}</OfflineContext.Provider>;
}

export function useOffline(): Offline {
  const offline = use(OfflineContext);
  if (offline === null) throw new Error('no offline provided: mount OfflineProvider');
  return offline;
}
