import { cleanupAsync } from '@testing-library/react-native';
import * as ReactNative from 'react-native';
import { createAppTelemetry, installTelemetry, stopTelemetry } from '@shared/telemetry';
import { __http } from '@testing/doubles/fetch.js';
import { memoryOutboxStore } from '@testing/fakes/telemetry/memoryOutbox';
import { sendTestTelemetry } from '@testing/testApi';
import { testLifecycle } from '@testing/testServices';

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
    installTelemetry(
      createAppTelemetry({
        store: memoryOutboxStore(),
        send: sendTestTelemetry,
        session: testLifecycle,
      }),
    );
    try {
      await warmUp();
    } finally {
      await cleanupAsync();
      __http.reset();
      await stopTelemetry();
    }
  }, WARM_UP_TIMEOUT_MS);
}
