import { createContext, useContext, useMemo, useSyncExternalStore } from 'react';
import type { ReactNode } from 'react';
import type { DownloadEntry } from '@features/download/core/lifecycle';
import type { StreamState } from '@features/download/core/stream';
import type { DownloadsService } from '@features/download/ports/downloadPorts';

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

export interface DownloadsView {
  readonly items: readonly DownloadEntry[];
  readonly stream: StreamState;
}

export function useDownloads(): DownloadsView {
  const service = useDownloadsService();
  const state = useSyncExternalStore(service.subscribe, service.getState);
  const { entries } = state.lifecycle;
  const items = useMemo(() => Object.values(entries), [entries]);
  return { items, stream: state.stream };
}
