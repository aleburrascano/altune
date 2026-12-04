import { renderHook } from '@testing-library/react-native';
import { testAppAuth, testTelemetry } from '@testing/testServices';
import type { ReactNode } from 'react';

import { SignInProvider, useAuthPort } from '@features/account/view/SignInProvider';
import type { AuthBrowser, AuthPort } from '@features/account/ports/ports';
import { supabaseAuthReasons } from '@features/account/adapters/supabase/authErrors';
import { intents, recovery } from '@features/account/__tests__/authTestUtils';
import { createSignInHealth } from '@features/account/core/signInHealth';
import { createAttemptLockoutStore } from '@features/account/core/attemptLockoutStore';

const port: AuthPort = {
  ...supabaseAuthReasons,
  reportSignInFailure: () => undefined,
};

const browser: AuthBrowser = {
  openAuthSession: () => Promise.resolve({ type: 'cancel' }),
  dismissAuthSession: () => undefined,
};

interface WrapperProps {
  children: ReactNode;
}

describe('SignInProvider', () => {
  it('provides the port to useAuthPort', () => {
    function wrapper({ children }: WrapperProps) {
      return (
        <SignInProvider
          auth={testAppAuth}
          port={port}
          browser={browser}
          lockout={createAttemptLockoutStore()}
          recovery={recovery}
          intents={intents}
          health={createSignInHealth(testTelemetry)}
        >
          {children}
        </SignInProvider>
      );
    }
    const { result } = renderHook(() => useAuthPort(), { wrapper });
    expect(result.current).toBe(port);
  });

  it('throws when no provider is mounted', () => {
    expect(() => renderHook(() => useAuthPort())).toThrow(
      'no auth port provided: mount SignInProvider',
    );
  });
});
