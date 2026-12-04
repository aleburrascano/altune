import { createAcquisition, type AcquisitionPort } from '@features/acquisition';
import { httpAcquisitionPort } from '@testing/testApi';
import { testLifecycle, testTelemetry } from '@testing/testServices';
import { detailAcquisition } from '@/mobile/bridges/detailToAcquisition';
import { acquisitionEffects } from '@/mobile/bridges/eventsToAcquisition';
import { libraryAcquisition } from '@/mobile/bridges/libraryToAcquisition';

export const testAcquisition = createAcquisition({
  onSignOut: testLifecycle.onSignOut,
  telemetry: testTelemetry,
});

export const testDetailAcquisition = detailAcquisition(
  testAcquisition,
  httpAcquisitionPort,
  testLifecycle,
);

export const testLibraryAcquisition = libraryAcquisition(
  testAcquisition,
  httpAcquisitionPort,
  testLifecycle,
);

export function libraryAcquisitionOn(port: AcquisitionPort) {
  return libraryAcquisition(testAcquisition, port, testLifecycle);
}

export function freshLibraryAcquisition() {
  return libraryAcquisition(
    createAcquisition({ onSignOut: () => () => undefined, telemetry: testTelemetry }),
    httpAcquisitionPort,
    testLifecycle,
  );
}

export const testAcquisitionEffects = acquisitionEffects(testAcquisition);
