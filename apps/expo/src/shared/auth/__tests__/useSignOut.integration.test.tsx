import React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, act } from '@testing-library/react-native';
import * as SecureStore from 'expo-secure-store';

import { useSignOut } from '@shared/auth';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { testAppAuth, TestServices } from '@testing/test/services';
const { __http } = require('@testing/doubles/fetch.js');

const authApi = { auth: testAppAuth.auth };

const MS_PER_SECOND = 1000;
const SESSION_LIFETIME_SECONDS = 3600;

interface WrapperProps {
  children: React.ReactNode;
}

function makeWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: WrapperProps) {
    return (
      <TestServices>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </TestServices>
    );
  };
}

describe('sign-out with the real auth client when the remote /logout cannot be reached', () => {
  const LOGOUT = 'POST /auth/v1/logout';

  async function storeSession(): Promise<void> {
    const session = {
      access_token: 'user-a-token',
      refresh_token: 'user-a-refresh',
      token_type: 'bearer',
      expires_in: 3600,
      expires_at: Math.floor(Date.now() / MS_PER_SECOND) + SESSION_LIFETIME_SECONDS,
      user: { id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', aud: 'authenticated' },
    };
    await SecureStore.setItemAsync('altune-auth-session-fixture', JSON.stringify(session));
  }

  beforeEach(() => {
    __http.reset();
    recordLogs();
  });

  it('emits SIGNED_OUT, leaves no session behind, and calls /logout exactly once', async () => {
    await storeSession();
    __http.fail(LOGOUT, new TypeError('Network request failed'));
    const events: string[] = [];
    const { data } = authApi.auth.onAuthStateChange((event) => {
      events.push(event);
    });
    const { result } = renderHook(() => useSignOut(), {
      wrapper: makeWrapper(new QueryClient()),
    });

    await act(async () => {
      await result.current.signOut();
    });
    data.subscription.unsubscribe();

    expect(events).toContain('SIGNED_OUT');
    expect((await authApi.auth.getSession()).data.session).toBeNull();
    expect(__http.countFor(LOGOUT)).toBe(1);
    expect(result.current.state.status).toBe('error');
  });
});
