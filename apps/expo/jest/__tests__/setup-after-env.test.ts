import { getConfig } from '@testing-library/react-native/build/config';
import { warn } from '@shared/log';
import { createAppTelemetry, createOutboxStore } from '@shared/telemetry';
import { __http } from '@testing/doubles/fetch.js';
import { EVENT_ROUTES } from '@testing/eventRoutes';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';
import { driveAppState, testAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { signInTestUser } from '@testing/signInTestUser';
import { sendTestTelemetry } from '@testing/test/api';
import {
  replaceTestTelemetry,
  testAppAuth,
  testDevice,
  testLifecycle,
  testTelemetry,
} from '@testing/test/services';

beforeEach(async () => {
  recordLogs();
  await signInTestUser();
});

describe('setup-after-env', () => {
  it('builds the test auth client over the app storage, so code that reads the session has one', async () => {
    const { data } = await testAppAuth.auth.getSession();
    expect(data.session?.user.id).toBe('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa');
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
          appState: testAppState,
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
    beforeAll(() => {
      driveAppState('background');
    });

    it('starts the next test in the foreground, not in the state an earlier one left', () => {
      expect(testAppState.isActive()).toBe(true);
    });
  });
});
