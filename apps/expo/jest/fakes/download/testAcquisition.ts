import { createAcquisition, type AcquisitionPort } from '@features/download';
import { httpAcquisitionPort } from '@testing/test/api';
import { testLifecycle, testTelemetry } from '@testing/test/services';
import { detailAcquisition } from '@/mobile/bridges/searchToDownload';
import { acquisitionEffects } from '@/mobile/bridges/eventsToDownload';
import { libraryAcquisition } from '@/mobile/bridges/libraryToDownload';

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
