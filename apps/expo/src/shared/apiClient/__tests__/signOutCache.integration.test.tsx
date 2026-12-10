import React from 'react';
import { TestServices } from '@testing/test/services';
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query';
import { renderHook, act, waitFor } from '@testing-library/react-native';
import * as SecureStore from 'expo-secure-store';

import { testApiClient } from '@testing/test/api';
import { useSignOut } from '@shared/auth';
import { STALE } from '@shared/query';
const { __http } = require('@testing/doubles/fetch.js');
const { apiFetch } = testApiClient;

const MS_PER_SECOND = 1000;
const SESSION_LIFETIME_SECONDS = 3600;
const FETCHES_AFTER_SIGN_OUT = 2;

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

describe('sign-out invalidates the React Query cache, verified by an authenticated query firing a fresh network fetch', () => {
  function useAuthenticatedLibraryQuery() {
    return useQuery({
      queryKey: ['library', 'tracks'],
      queryFn: () => apiFetch('/v1/library/tracks'),
    });
  }

  const USER_IDS = {
    a: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
    b: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',
  };

  async function storeSessionFor(user: 'a' | 'b'): Promise<void> {
    const session = {
      access_token: `user-${user}-token`,
      refresh_token: `user-${user}-refresh`,
      token_type: 'bearer',
      expires_in: 3600,
      expires_at: Math.floor(Date.now() / MS_PER_SECOND) + SESSION_LIFETIME_SECONDS,
      user: { id: USER_IDS[user], aud: 'authenticated' },
    };
    await SecureStore.setItemAsync('altune-auth-session-fixture', JSON.stringify(session));
  }

  beforeEach(() => {
    __http.reset();
  });

  it('a representative authenticated hook (a library-tracks query), remounted after sign-out, re-fetches over the network instead of serving what was cached for the previous user', async () => {
    await storeSessionFor('a');
    __http.reply('POST /auth/v1/logout', { status: 204 });
    __http.reply('GET /v1/library/tracks', {
      status: 200,
      json: [{ id: 'track-owned-by-user-a' }],
    });

    const queryClient = new QueryClient();
    const wrapper = makeWrapper(queryClient);

    const firstMount = renderHook(() => useAuthenticatedLibraryQuery(), { wrapper });
    await waitFor(() => expect(firstMount.result.current.isSuccess).toBe(true));
    expect(__http.countFor('GET /v1/library/tracks')).toBe(1);
    firstMount.unmount();

    const signOut = renderHook(() => useSignOut(), { wrapper });
    await act(async () => {
      await signOut.result.current.signOut();
    });
    signOut.unmount();
    await storeSessionFor('b');

    const secondMount = renderHook(() => useAuthenticatedLibraryQuery(), { wrapper });
    await waitFor(() => expect(secondMount.result.current.isSuccess).toBe(true));

    expect(__http.countFor('GET /v1/library/tracks')).toBe(FETCHES_AFTER_SIGN_OUT);
    secondMount.unmount();
  });

  it('the cache is fully cleared, not merely marked stale — an infinite staleTime would otherwise let the remounted query reuse the previous user’s cached data with no fetch at all', async () => {
    await storeSessionFor('a');
    __http.reply('POST /auth/v1/logout', { status: 204 });
    __http.reply('GET /v1/library/tracks', { status: 200, json: [{ id: 'track-1' }] });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { staleTime: STALE.untilEvent } },
    });
    const wrapper = makeWrapper(queryClient);

    const firstMount = renderHook(() => useAuthenticatedLibraryQuery(), { wrapper });
    await waitFor(() => expect(firstMount.result.current.isSuccess).toBe(true));
    expect(__http.countFor('GET /v1/library/tracks')).toBe(1);
    firstMount.unmount();

    const signOut = renderHook(() => useSignOut(), { wrapper });
    await act(async () => {
      await signOut.result.current.signOut();
    });
    signOut.unmount();
    await storeSessionFor('b');

    const secondMount = renderHook(() => useAuthenticatedLibraryQuery(), { wrapper });
    await waitFor(() => expect(secondMount.result.current.isSuccess).toBe(true));

    expect(__http.countFor('GET /v1/library/tracks')).toBe(FETCHES_AFTER_SIGN_OUT);
    secondMount.unmount();
  });
});
