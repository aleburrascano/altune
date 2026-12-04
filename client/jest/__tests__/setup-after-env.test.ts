import { getConfig } from '@testing-library/react-native/build/config';
import { warn } from '@shared/log';
import { subscribeAppState, type AppLifecycleState } from '@shared/lifecycle';
import { createAppTelemetry, createOutboxStore } from '@shared/telemetry';
import { __http } from '@testing/doubles/fetch.js';
import { EVENT_ROUTES } from '@testing/eventRoutes';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';
import { driveAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { signInTestUser } from '@testing/signInTestUser';
import { sendTestTelemetry } from '@testing/testApi';
import {
  replaceTestTelemetry,
  testAppAuth,
  testDevice,
  testLifecycle,
  testTelemetry,
} from '@testing/testServices';

beforeEach(async () => {
  recordLogs();
  await signInTestUser();
});

describe('setup-after-env', () => {
  it('builds the test auth client over the app storage, so code that reads the session has one', () => {
    const storageKey: unknown = Reflect.get(testAppAuth.auth, 'storageKey');
    expect(storageKey).toBe('sb-fixture-auth-token');
  });

  it('raises the RNTL asyncUtilTimeout so waitFor tolerates a loaded machine', () => {
    expect(getConfig().asyncUtilTimeout).toBe(5000);
  });

  describe('outbox reset between tests', () => {
    beforeAll(async () => {
      recordLogs();
      await signInTestUser();
      replaceTestTelemetry(
        createAppTelemetry({
          store: createOutboxStore(createMemoryFileStore(), { warn }),
          send: sendTestTelemetry,
          session: testLifecycle,
          appVersion: testDevice.appVersion,
        }),
      );
      __http.fail(EVENT_ROUTES);
      await testTelemetry.enqueueCritical({ type: 'user_action' });
      __http.reply(EVENT_ROUTES, { status: 204 });
      await testTelemetry.enqueueCritical({ type: 'user_action' });
      expect(__http.countFor(EVENT_ROUTES)).toBe(1);
    });

    it('starts the next test with no backoff suppressing the flush', async () => {
      __http.reply(EVENT_ROUTES, { status: 204 });
      await testTelemetry.enqueueCritical({ type: 'user_action' });
      expect(__http.countFor(EVENT_ROUTES)).toBe(1);
    });
  });

  describe('logger reset between tests', () => {
    let earlier: { warnings: unknown[] };

    beforeAll(() => {
      earlier = recordLogs();
    });

    it('starts the next test on the console, not on a recorder an earlier one installed', () => {
      warn('[setup] this warning must not reach the earlier recorder');
      expect(earlier.warnings).toEqual([]);
    });
  });

  describe('app state reset between tests', () => {
    const heard: AppLifecycleState[] = [];
    let earlier: { change(state: AppLifecycleState): void };

    beforeAll(() => {
      earlier = driveAppState();
      subscribeAppState((state) => heard.push(state));
    });

    it('starts the next test on the native app state, not on a driver an earlier one installed', () => {
      earlier.change('background');
      expect(heard).toEqual([]);
    });
  });
});
