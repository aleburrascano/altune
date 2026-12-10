import { createApiClient, systemFetch } from '@shared/apiClient';
import { createTelemetrySender } from '@shared/telemetry';
import { testDevice } from '@testing/test/device';
import { testApiAuth, testExpiry } from '@testing/test/session';
import { createApis } from '@/mobile/wiring/apis';

export const TEST_API_BASE = 'http://127.0.0.1:8000';

const STEP = 0.137;

export function steppingRandom(): () => number {
  let draws = 0;
  return () => {
    draws += 1;
    return (draws * STEP) % 1;
  };
}

export function createTestApiClient() {
  return createApiClient({
    baseUrl: TEST_API_BASE,
    fetch: systemFetch,
    random: steppingRandom(),
    auth: testApiAuth,
    expiry: testExpiry,
    device: testDevice,
  });
}

export const testApiClient = createTestApiClient();

export const testApis = createApis(testApiClient);

export const sendTestTelemetry = createTelemetrySender(testApiClient);
