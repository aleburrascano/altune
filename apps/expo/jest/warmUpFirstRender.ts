import { cleanupAsync } from '@testing-library/react-native';
import * as ReactNative from 'react-native';
import { __http } from '@testing/doubles/fetch.js';
import { memoryOutboxStore } from '@testing/fakes/telemetry/memoryOutbox';
import { sendTestTelemetry } from '@testing/test/api';
import { testAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { replaceTestTelemetry, stopTestTelemetry, testLifecycle } from '@testing/test/services';
import { createAppTelemetry } from '@shared/telemetry';
import { testDevice } from '@testing/test/device';

const WARM_UP_TIMEOUT_MS = 30000;

const LAZY_REACT_NATIVE_EXPORTS_A_FIRST_RENDER_READS = [
  'AccessibilityInfo',
  'ActivityIndicator',
  'Alert',
  'Animated',
  'AppState',
  'FlatList',
  'Modal',
  'Pressable',
  'ScrollView',
  'Text',
  'TextInput',
  'useWindowDimensions',
] as const;

function requireLazyExportsWhileTheTestFileImportsNotInsideTheTimedHook(): void {
  for (const name of LAZY_REACT_NATIVE_EXPORTS_A_FIRST_RENDER_READS) void ReactNative[name];
}

export function warmUpFirstRender(warmUp: () => Promise<void>): void {
  requireLazyExportsWhileTheTestFileImportsNotInsideTheTimedHook();

  beforeAll(async () => {
    replaceTestTelemetry(
      createAppTelemetry({
        store: memoryOutboxStore(),
        send: sendTestTelemetry,
        session: testLifecycle,
        appState: testAppState,
        appVersion: testDevice.appVersion,
      }),
    );
    try {
      await warmUp();
    } finally {
      await cleanupAsync();
      __http.reset();
      await stopTestTelemetry();
    }
  }, WARM_UP_TIMEOUT_MS);
}
