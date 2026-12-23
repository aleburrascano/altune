import type { DownloadsService, DownloadsState } from '@features/download/ports/downloadPorts';
import type { ReactNode } from 'react';
import { createContext, useContext, useSyncExternalStore } from 'react';

const DownloadsContext = createContext<DownloadsService | null>(null);

interface DownloadsProviderProps {
  service: DownloadsService;
  children: ReactNode;
}

export function DownloadsProvider({ service, children }: DownloadsProviderProps) {
  return <DownloadsContext.Provider value={service}>{children}</DownloadsContext.Provider>;
}

export function useDownloadsService(): DownloadsService {
  const service = useContext(DownloadsContext);
  if (service === null) throw new Error('useDownloadsService needs a DownloadsProvider above it');
  return service;
}

export function useDownloads(): DownloadsState {
  const service = useDownloadsService();
  return useSyncExternalStore(service.subscribe, service.getState);
}
