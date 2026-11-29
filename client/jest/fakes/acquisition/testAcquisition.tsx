import type { ReactElement, ReactNode } from 'react';

import { onSignOut } from '@shared/session';
import {
  AcquisitionProvider,
  createAcquisition,
  httpAcquisitionPort,
  type AcquisitionPort,
} from '@features/acquisition';
import { detailAcquisition } from '@/mobile/wiring/bridges/detailToAcquisition';
import { acquisitionEffects } from '@/mobile/wiring/bridges/eventsToAcquisition';
import { libraryAcquisition } from '@/mobile/wiring/bridges/libraryToAcquisition';

export const testAcquisition = createAcquisition({ onSignOut });

export const testDetailAcquisition = detailAcquisition(testAcquisition);

export const testLibraryAcquisition = libraryAcquisition(testAcquisition);

export function freshLibraryAcquisition() {
  return libraryAcquisition(createAcquisition({ onSignOut: () => () => undefined }));
}

export const testAcquisitionEffects = acquisitionEffects(testAcquisition);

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
