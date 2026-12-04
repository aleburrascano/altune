import { onSignOut } from '@shared/session';
import { createAcquisition, type AcquisitionPort } from '@features/acquisition';
import { httpAcquisitionPort } from '@testing/testApi';
import { detailAcquisition } from '@/mobile/bridges/detailToAcquisition';
import { acquisitionEffects } from '@/mobile/bridges/eventsToAcquisition';
import { libraryAcquisition } from '@/mobile/bridges/libraryToAcquisition';

export const testAcquisition = createAcquisition({ onSignOut });

export const testDetailAcquisition = detailAcquisition(testAcquisition, httpAcquisitionPort);

export const testLibraryAcquisition = libraryAcquisition(testAcquisition, httpAcquisitionPort);

export function libraryAcquisitionOn(port: AcquisitionPort) {
  return libraryAcquisition(testAcquisition, port);
}

export function freshLibraryAcquisition() {
  return libraryAcquisition(
    createAcquisition({ onSignOut: () => () => undefined }),
    httpAcquisitionPort,
  );
}

export const testAcquisitionEffects = acquisitionEffects(testAcquisition);
