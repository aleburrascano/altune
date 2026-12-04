import { createMemoryNavigator } from '@testing/fakes/navigation/inMemoryNavigator';

import { nativeLinkEvents } from '@features/account/adapters/native/nativeLinkEvents';
import { startAppAuthDeepLinks } from '@features/account/shell/authDeepLinks';
import { createShowFailure, platformDialogs } from '@shared/ui';
import {
  createSupabaseAuthMock,
  intents,
  testLinkHost,
} from '@features/account/__tests__/authTestUtils';
import { testTelemetry } from '@testing/testServices';
import { flushPromises } from '@testing/flushPromises';

const WEB_CALLBACK_PATH = '/auth/callback?code=web-code';

const { exchangeCodeForSession, verifyOtp } = createSupabaseAuthMock(
  'exchangeCodeForSession',
  'verifyOtp',
);

function flushMacrotask(): Promise<void> {
  return flushPromises();
}

describe('auth deep links on web leave the page URL to the route (#2924)', () => {
  it('spends no credential on the page URL when the app starts its deep links', async () => {
    window.history.pushState({}, '', WEB_CALLBACK_PATH);

    const stop = startAppAuthDeepLinks(nativeLinkEvents, createMemoryNavigator(), intents, {
      host: testLinkHost,
      showFailure: createShowFailure({ telemetry: testTelemetry, dialogs: platformDialogs }),
    });
    await flushMacrotask();
    stop();

    expect(exchangeCodeForSession).not.toHaveBeenCalled();
    expect(verifyOtp).not.toHaveBeenCalled();
  });

  it('hands no url event to the listener when the page posts a message', async () => {
    const listener = jest.fn();
    const stop = nativeLinkEvents.subscribeUrl(listener);

    window.history.pushState({}, '', WEB_CALLBACK_PATH);
    window.dispatchEvent(new MessageEvent('message'));
    await flushMacrotask();
    stop();

    expect(listener).not.toHaveBeenCalled();
  });
});
