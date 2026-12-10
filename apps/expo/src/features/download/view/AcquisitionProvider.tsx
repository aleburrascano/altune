import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { Acquisition } from '@features/download/core/acquisition/create';

const AcquisitionContext = createContext<Acquisition | null>(null);

interface AcquisitionProviderProps {
  acquisition: Acquisition;
  children: ReactNode;
}

export function AcquisitionProvider({
  acquisition,
  children,
}: AcquisitionProviderProps): ReactElement {
  return <AcquisitionContext.Provider value={acquisition}>{children}</AcquisitionContext.Provider>;
}

export function useAcquisition(): Acquisition {
  const acquisition = use(AcquisitionContext);
  if (acquisition === null) throw new Error('no acquisition provided: mount AcquisitionProvider');
  return acquisition;
}
