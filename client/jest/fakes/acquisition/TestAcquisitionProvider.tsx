import type { ReactElement, ReactNode } from 'react';

import {
  AcquisitionProvider,
  httpAcquisitionPort,
  type AcquisitionPort,
} from '@features/acquisition';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';

interface TestAcquisitionProps {
  port?: AcquisitionPort;
  children: ReactNode;
}

export function TestAcquisitionProvider({ port, children }: TestAcquisitionProps): ReactElement {
  return (
    <AcquisitionProvider port={port ?? httpAcquisitionPort} acquisition={testAcquisition}>
      {children}
    </AcquisitionProvider>
  );
}
