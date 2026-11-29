import { createContext, use, useMemo } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { Acquisition } from '@features/acquisition/core/acquisition';
import type { AcquisitionPort } from '@features/acquisition/ports/ports';

interface AcquisitionDeps {
  port: AcquisitionPort;
  acquisition: Acquisition;
}

const AcquisitionContext = createContext<AcquisitionDeps | null>(null);

interface AcquisitionProviderProps extends AcquisitionDeps {
  children: ReactNode;
}

export function AcquisitionProvider({
  port,
  acquisition,
  children,
}: AcquisitionProviderProps): ReactElement {
  const deps = useMemo(() => ({ port, acquisition }), [port, acquisition]);
  return <AcquisitionContext.Provider value={deps}>{children}</AcquisitionContext.Provider>;
}

function useAcquisitionDeps(): AcquisitionDeps {
  const deps = use(AcquisitionContext);
  if (deps === null) throw new Error('no acquisition provided: mount AcquisitionProvider');
  return deps;
}

export function useAcquisitionPort(): AcquisitionPort {
  return useAcquisitionDeps().port;
}

export function useAcquisition(): Acquisition {
  return useAcquisitionDeps().acquisition;
}
