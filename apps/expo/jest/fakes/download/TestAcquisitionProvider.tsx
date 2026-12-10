import type { ReactElement, ReactNode } from 'react';

import { AcquisitionProvider } from '@features/download';
import { testAcquisition } from '@testing/fakes/download/testAcquisition';
import { TestServices } from '@testing/test/services';

export function TestAcquisitionProvider({ children }: { children: ReactNode }): ReactElement {
  return (
    <TestServices>
      <AcquisitionProvider acquisition={testAcquisition}>{children}</AcquisitionProvider>
    </TestServices>
  );
}
