import { warn } from '@shared/log';
import { createAppTelemetry, createOutboxStore, type Telemetry } from '@shared/telemetry';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';
import { sendTestTelemetry } from '@testing/test/apiClient';
import { testAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { testDevice } from '@testing/test/device';
import { testLifecycle } from '@testing/test/session';

export function createTestTelemetry(): Telemetry {
  return createAppTelemetry({
    store: createOutboxStore(createMemoryFileStore(), { warn }),
    send: (event) => sendTestTelemetry(event),
    session: testLifecycle,
    appState: testAppState,
    appVersion: testDevice.appVersion,
  });
}

let current: Telemetry | null = null;

function live(): Telemetry {
  current ??= createTestTelemetry();
  return current;
}

export function replaceTestTelemetry(next: Telemetry): void {
  current?.dispose();
  current = next;
}

export function resetTestTelemetry(): void {
  replaceTestTelemetry(createTestTelemetry());
}

export async function stopTestTelemetry(): Promise<void> {
  await current?.stop();
  const stopped = createTestTelemetry();
  stopped.dispose();
  current = stopped;
}

export const testTelemetry: Telemetry = {
  recordEvent: (...args) => live().recordEvent(...args),
  getSessionId: () => live().getSessionId(),
  enqueueCritical: (...args) => live().enqueueCritical(...args),
  flushOutbox: () => live().flushOutbox(),
  reportClientError: (...args) => live().reportClientError(...args),
  installGlobalErrorReporting: (...args) => live().installGlobalErrorReporting(...args),
  recordUserAction: (...args) => live().recordUserAction(...args),
  recordFailureShown: (...args) => live().recordFailureShown(...args),
  setOutboxOwner: (...args) => live().setOutboxOwner(...args),
  onBackground: (...args) => live().onBackground(...args),
  dispose: () => live().dispose(),
  stop: () => live().stop(),
  followSignedInUser: () => live().followSignedInUser(),
};
