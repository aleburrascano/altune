import { createElement, type ReactElement, type ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react-native';

import {
  onSignOut,
  testAppAuth,
  testDevice,
  testTelemetry,
  TestServices,
} from '@testing/testServices';

import { appLinkHost } from '@features/account/core/authRedirect';
import { createAttemptLockoutStore } from '@features/account/core/attemptLockoutStore';
import { createRecoveryUnlockStore } from '@features/account/core/recoveryUnlockStore';
import { createSignInHealth } from '@features/account/core/signInHealth';
import { createAuthIntents } from '@features/account/shell/completeAuthIntent';
import { SignInProvider } from '@features/account/view/SignInProvider';
import type {
  AuthBrowser,
  AuthIntents,
  AuthPort,
  AuthReasons,
  AuthRouter,
} from '@features/account/ports/ports';
import { supabaseAuthReasons } from '@features/account/adapters/supabase/authErrors';
import type { AuthLinkIntent } from '@features/account/core/parseAuthLink';
import { partialOf } from '@testing/typedDoubles';
import type { Dialogs } from '@shared/ui';

type SupabaseAuthClient = typeof testAppAuth.auth;
type AuthClient = ReturnType<typeof testAppAuth.authIntentClient>;

export const recovery = createRecoveryUnlockStore(onSignOut);

export const testLinkHost = appLinkHost(testDevice);

let lockout = createAttemptLockoutStore();

function resetLockouts(): void {
  lockout = createAttemptLockoutStore();
}

let authOverride: AuthClient | undefined;
let health = createSignInHealth(testTelemetry);
let currentIntents = newIntents();

function newIntents(): AuthIntents {
  return createAuthIntents({
    recovery,
    health,
    authClient: () => authOverride ?? testAppAuth.authIntentClient(),
  });
}

export function resetConsumedCredential(): void {
  health = createSignInHealth(testTelemetry);
  currentIntents = newIntents();
}

export function flushSignInHealth(): void {
  health.flush();
}

export const intents: AuthIntents = {
  complete: (intent, router) => currentIntents.complete(intent, router),
};

export function completeAuthIntent(intent: AuthLinkIntent, router: AuthRouter, auth: AuthClient) {
  authOverride = auth;
  try {
    return currentIntents.complete(intent, router);
  } finally {
    authOverride = undefined;
  }
}

export function createSupabaseAuthMock<M extends keyof SupabaseAuthClient>(
  ...methods: M[]
): Record<M, jest.Mock> {
  const mocked = methods.map((method) => [method, jest.fn()] as const);
  const mockedByMethod = partialOf<Record<M, jest.Mock>>(Object.fromEntries(mocked));
  Object.assign(testAppAuth.auth, mockedByMethod);
  beforeEach(() => {
    for (const [, mock] of mocked) mock.mockReset();
    resetLockouts();
  });
  return mockedByMethod;
}

export type AuthPortMock = AuthReasons & {
  reportSignInFailure: jest.Mock<void, Parameters<AuthPort['reportSignInFailure']>>;
};

export function createAuthPortMock(): AuthPortMock {
  return {
    ...supabaseAuthReasons,
    reportSignInFailure: jest.fn<void, Parameters<AuthPort['reportSignInFailure']>>(),
  };
}

export type AuthBrowserMock = {
  [K in keyof AuthBrowser]: jest.Mock<ReturnType<AuthBrowser[K]>, Parameters<AuthBrowser[K]>>;
};

export function createAuthBrowserMock(): AuthBrowserMock {
  return {
    openAuthSession: jest.fn<
      ReturnType<AuthBrowser['openAuthSession']>,
      Parameters<AuthBrowser['openAuthSession']>
    >(),
    dismissAuthSession: jest.fn<
      ReturnType<AuthBrowser['dismissAuthSession']>,
      Parameters<AuthBrowser['dismissAuthSession']>
    >(),
  };
}

interface AuthPortWrapperProps {
  children: ReactNode;
}

export function authPortWrapper(
  port: AuthPort = createAuthPortMock(),
  browser: AuthBrowser = createAuthBrowserMock(),
  dialogs?: Dialogs,
) {
  return function AuthPortWrapper({ children }: AuthPortWrapperProps): ReactElement {
    const props = {
      auth: testAppAuth,
      port,
      browser,
      lockout,
      recovery,
      intents,
      health,
      children,
    };
    return createElement(TestServices, { dialogs }, createElement(SignInProvider, props));
  };
}

export async function runAsyncAuthHook<H extends { state: unknown }>(
  useHook: () => H,
  invoke: (hook: H) => Promise<void>,
  port: AuthPort = createAuthPortMock(),
  browser: AuthBrowser = createAuthBrowserMock(),
): Promise<H['state']> {
  const { result } = renderHook(useHook, { wrapper: authPortWrapper(port, browser) });
  await act(async () => {
    await invoke(result.current);
  });
  return result.current.state;
}
