import { createContext, use, type ReactNode } from 'react';

import type { DetailHandoffs } from '@shared/navigation/core/detailHandoff';

const DetailHandoffsContext = createContext<DetailHandoffs | null>(null);

interface DetailHandoffsProviderProps {
  handoffs: DetailHandoffs;
  children: ReactNode;
}

export function DetailHandoffsProvider({ handoffs, children }: DetailHandoffsProviderProps) {
  return (
    <DetailHandoffsContext.Provider value={handoffs}>{children}</DetailHandoffsContext.Provider>
  );
}

export function useDetailHandoffs(): DetailHandoffs {
  const handoffs = use(DetailHandoffsContext);
  if (handoffs === null) {
    throw new Error('useDetailHandoffs needs a DetailHandoffsProvider above it');
  }
  return handoffs;
}
