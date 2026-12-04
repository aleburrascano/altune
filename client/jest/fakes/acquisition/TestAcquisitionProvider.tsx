import type { ReactElement, ReactNode } from 'react';

import { AcquisitionProvider } from '@features/acquisition';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestServices } from '@testing/testServices';

export function TestAcquisitionProvider({ children }: { children: ReactNode }): ReactElement {
  return (
    <TestServices>
      <AcquisitionProvider acquisition={testAcquisition}>{children}</AcquisitionProvider>
    </TestServices>
  );
}
