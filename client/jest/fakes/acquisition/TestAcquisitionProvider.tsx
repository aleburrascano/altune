import type { ReactElement, ReactNode } from 'react';

import { AcquisitionProvider } from '@features/acquisition';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';

export function TestAcquisitionProvider({ children }: { children: ReactNode }): ReactElement {
  return <AcquisitionProvider acquisition={testAcquisition}>{children}</AcquisitionProvider>;
}
