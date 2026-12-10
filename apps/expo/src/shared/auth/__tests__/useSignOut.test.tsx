import React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, act } from '@testing-library/react-native';

import * as SecureStore from 'expo-secure-store';

import { ApiError, NetworkError } from '@shared/failure';

import { createAppAuth, useSignOut } from '@shared/auth';
import { onSignOut, TestServices } from '@testing/test/services';
import { authClientOver } from '@testing/fakeAuthClient';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';

const mockSignOut = jest.fn<Promise<unknown>, unknown[]>();
const SESSION_KEY = 'altune-auth-session-fixture';
const REFUSED_STATUS = 400;
const GLOBAL_THEN_LOCAL_SIGN_OUTS = 2;
const AUTH_CALL_TIMEOUT_MS = 15_000;

const signOutAuth = createAppAuth({
  ...authClientOver({ signOut: (...args: unknown[]) => mockSignOut(...args) }),
  clearPersistedSession: () => SecureStore.deleteItemAsync(SESSION_KEY),
});

interface SecureStoreDouble {
  __secureStore: {
    seed(key: string, value: string): void;
    read(key: string): string | undefined;
    failNext(operation: 'delete', error?: Error): void;
  };
}

const { __secureStore: secureStore } = jest.requireMock<SecureStoreDouble>('expo-secure-store');
const STORED_SESSION = '{"access_token":"stored"}';

interface WrapperProps {
  children: React.ReactNode;
}

function createWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: WrapperProps) {
    return (
      <TestServices auth={signOutAuth}>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </TestServices>
    );
  };
}

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

beforeEach(() => {
  mockSignOut.mockReset();
  secureStore.seed(SESSION_KEY, STORED_SESSION);
  recordLogs();
});

describe('useSignOut(): the error ? … : … branch on the settled signOut() result', () => {
  it.each([
    ['error: null', { status: 'ok' }, () => mockSignOut.mockResolvedValue({ error: null })],
    [
      'a non-null error object (offline / API blip)',
      { status: 'error', error: new ApiError(REFUSED_STATUS, 'sign-out was refused with 400') },
      () =>
        mockSignOut.mockResolvedValue({
          error: { message: 'invalid_grant', status: REFUSED_STATUS },
        }),
    ],
    [
      'a thrown/rejected signOut() call',
      { status: 'error', error: new Error('network request failed') },
      () => mockSignOut.mockRejectedValue(new Error('network request failed')),
    ],
  ] as const)(
    '%s -> state becomes %s, and the query cache is cleared regardless',
    async (_label, expectedState, arrange) => {
      arrange();
      const queryClient = new QueryClient();
      queryClient.setQueryData(['library', 'tracks'], ['cached-track']);

      const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

      await act(async () => {
        await result.current.signOut();
      });

      expect(result.current.state).toEqual(expectedState);
      expect(queryClient.getQueryData(['library', 'tracks'])).toBeUndefined();
      if (expectedState.status === 'error') {
        expect(secureStore.read(SESSION_KEY)).toBeUndefined();
      } else {
        expect(secureStore.read(SESSION_KEY)).toBe(STORED_SESSION);
      }
    },
  );
});

describe('useSignOut(): idle -> loading -> ok, with loading actually observable mid-flight', () => {
  it('reports idle before signOut() is called, loading synchronously once invoked, then ok once it resolves', async () => {
    const gate = deferred<{ error: null }>();
    mockSignOut.mockReturnValueOnce(gate.promise);
    const queryClient = new QueryClient();
    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    expect(result.current.state).toEqual({ status: 'idle' });

    let signOutCall!: Promise<void>;
    act(() => {
      signOutCall = result.current.signOut();
    });

    expect(result.current.state).toEqual({ status: 'loading' });

    await act(async () => {
      gate.resolve({ error: null });
      await signOutCall;
    });

    expect(result.current.state).toEqual({ status: 'ok' });
  });
});

describe('useSignOut(): cache invalidation is exact, not merely spied on', () => {
  it('drops every distinct cached entry on a successful sign-out', async () => {
    mockSignOut.mockResolvedValue({ error: null });
    const queryClient = new QueryClient();
    queryClient.setQueryData(['library', 'tracks'], [{ id: 'track-1' }]);
    queryClient.setQueryData(['playlists', 'detail', 'playlist-1'], { id: 'playlist-1' });
    queryClient.setQueryData(['session'], { userId: 'user-1' });

    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    await act(async () => {
      await result.current.signOut();
    });

    expect(queryClient.getQueryData(['library', 'tracks'])).toBeUndefined();
    expect(queryClient.getQueryData(['playlists', 'detail', 'playlist-1'])).toBeUndefined();
    expect(queryClient.getQueryData(['session'])).toBeUndefined();
    expect(queryClient.getQueryCache().getAll()).toHaveLength(0);
  });

  it('drops every distinct cached entry even when the sign-out request fails', async () => {
    mockSignOut.mockRejectedValue(new Error('network down'));
    const queryClient = new QueryClient();
    queryClient.setQueryData(['library', 'tracks'], [{ id: 'track-1' }]);
    queryClient.setQueryData(['session'], { userId: 'user-1' });

    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    await act(async () => {
      await result.current.signOut();
    });

    expect(queryClient.getQueryCache().getAll()).toHaveLength(0);
  });
});

describe('useSignOut(): sequential replay', () => {
  it('signing out twice in a row is safe and lands in the same coherent terminal state both times', async () => {
    mockSignOut.mockResolvedValue({ error: null });
    const queryClient = new QueryClient();
    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    await act(async () => {
      await result.current.signOut();
    });
    expect(result.current.state).toEqual({ status: 'ok' });

    await act(async () => {
      await result.current.signOut();
    });
    expect(result.current.state).toEqual({ status: 'ok' });
    expect(mockSignOut).toHaveBeenCalledTimes(GLOBAL_THEN_LOCAL_SIGN_OUTS);
  });
});

describe('useSignOut(): ordering — the cache clear must not race the SDK call', () => {
  it('clears an entry written mid-flight, after signOut() has already settled — a refetch that lands on the still-valid session must not survive', async () => {
    const gate = deferred<{ error: null }>();
    mockSignOut.mockReturnValueOnce(gate.promise);
    const queryClient = new QueryClient();

    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    let signOutCall!: Promise<void>;
    act(() => {
      signOutCall = result.current.signOut();
    });

    act(() => {
      queryClient.setQueryData(['library', 'tracks'], ['still-valid-session-data']);
    });
    expect(queryClient.getQueryData(['library', 'tracks'])).toEqual(['still-valid-session-data']);

    await act(async () => {
      gate.resolve({ error: null });
      await signOutCall;
    });

    expect(queryClient.getQueryData(['library', 'tracks'])).toBeUndefined();
  });
});

describe('useSignOut(): re-entry is gated by the caller, so loading must be observable before the first await', () => {
  it('exposes loading synchronously on the same tick signOut() is invoked, which is what every caller disables its control on', () => {
    const gate = deferred<{ error: null }>();
    mockSignOut.mockReturnValueOnce(gate.promise);
    const queryClient = new QueryClient();
    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    let firstCall!: Promise<void>;
    act(() => {
      firstCall = result.current.signOut();
    });

    expect(result.current.state).toEqual({ status: 'loading' });
    gate.resolve({ error: null });
    return act(async () => {
      await firstCall;
    });
  });
});

describe('useSignOut(): clearing the stored session is best-effort — a keychain failure never derails sign-out', () => {
  it('the API-refused branch still reports the sign-out failure and clears the cache when the stored session cannot be deleted', async () => {
    mockSignOut.mockResolvedValue({ error: { message: 'invalid_grant', status: REFUSED_STATUS } });
    secureStore.failNext('delete', new Error('storage wipe failed'));
    const queryClient = new QueryClient();
    queryClient.setQueryData(['library', 'tracks'], ['cached-track']);

    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    await act(async () => {
      await result.current.signOut();
    });

    expect(result.current.state).toEqual({
      status: 'error',
      error: new ApiError(REFUSED_STATUS, 'sign-out was refused with 400'),
    });
    expect(queryClient.getQueryData(['library', 'tracks'])).toBeUndefined();
  });

  it('the thrown/rejected signOut() branch still reports the sign-out failure and clears the cache when the stored session also cannot be deleted', async () => {
    mockSignOut.mockRejectedValue(new Error('network request failed'));
    secureStore.failNext('delete', new Error('storage wipe failed'));
    const queryClient = new QueryClient();
    queryClient.setQueryData(['library', 'tracks'], ['cached-track']);

    const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

    await act(async () => {
      await result.current.signOut();
    });

    expect(result.current.state).toEqual({
      status: 'error',
      error: new Error('network request failed'),
    });
    expect(queryClient.getQueryData(['library', 'tracks'])).toBeUndefined();
  });
});

describe('useSignOut(): a failed remote sign-out still ends the local session', () => {
  const remoteFailures = [
    [
      'returns an error',
      () => mockSignOut.mockResolvedValueOnce({ error: { message: 'fetch failed', status: 0 } }),
    ],
    ['rejects', () => mockSignOut.mockRejectedValueOnce(new Error('network request failed'))],
  ] as const;

  it.each(remoteFailures)(
    'when the remote call %s, signs out with scope local after the stored session is cleared',
    async (_label, arrange) => {
      arrange();
      let storedAtLocalSignOut: string | undefined = STORED_SESSION;
      mockSignOut.mockImplementationOnce(function captureStoredSession() {
        storedAtLocalSignOut = secureStore.read(SESSION_KEY);
        return Promise.resolve({ error: null });
      });
      const { result } = renderHook(() => useSignOut(), {
        wrapper: createWrapper(new QueryClient()),
      });

      await act(async () => {
        await result.current.signOut();
      });

      expect(mockSignOut).toHaveBeenCalledTimes(GLOBAL_THEN_LOCAL_SIGN_OUTS);
      expect(mockSignOut).toHaveBeenLastCalledWith({ scope: 'local' });
      expect(storedAtLocalSignOut).toBeUndefined();
    },
  );

  it.each(remoteFailures)(
    'when the remote call %s and the local sign-out fails too, reports the remote failure and still clears local data',
    async (_label, arrange) => {
      arrange();
      mockSignOut.mockRejectedValueOnce(new Error('local teardown failed'));
      const cleanup = jest.fn();
      const unregister = onSignOut(cleanup);
      const queryClient = new QueryClient();
      queryClient.setQueryData(['library', 'tracks'], ['cached-track']);
      const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

      await act(async () => {
        await result.current.signOut();
      });

      expect(mockSignOut).toHaveBeenLastCalledWith({ scope: 'local' });
      expect(result.current.state.status).toBe('error');
      expect(JSON.stringify(result.current.state)).not.toContain('local teardown failed');
      expect(queryClient.getQueryData(['library', 'tracks'])).toBeUndefined();
      expect(cleanup).toHaveBeenCalledTimes(1);
      unregister();
    },
  );
});

describe('auth deadline', () => {
  let logs: RecordedLogs;

  beforeEach(() => {
    jest.useFakeTimers();
    mockSignOut.mockReset();
    mockSignOut.mockReturnValue(new Promise(() => undefined));
    secureStore.seed(SESSION_KEY, STORED_SESSION);
    logs = recordLogs();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  describe('useSignOut() when the auth server never answers', () => {
    it('settles as a NetworkError(timeout) at 15000ms and still clears the previous user local data', async () => {
      const cleanup = jest.fn();
      const unregister = onSignOut(cleanup);
      const queryClient = new QueryClient();
      queryClient.setQueryData(['library', 'tracks'], ['cached-track']);
      const { result } = renderHook(() => useSignOut(), { wrapper: createWrapper(queryClient) });

      let signOutCall!: Promise<void>;
      act(() => {
        signOutCall = result.current.signOut();
      });

      await act(async () => {
        jest.advanceTimersByTime(AUTH_CALL_TIMEOUT_MS - 1);
      });
      expect(result.current.state).toEqual({ status: 'loading' });
      expect(cleanup).not.toHaveBeenCalled();

      await act(async () => {
        jest.advanceTimersByTime(1);
      });
      await act(async () => {
        jest.advanceTimersByTime(AUTH_CALL_TIMEOUT_MS);
        await signOutCall;
      });

      const { state } = result.current;
      expect(state.status).toBe('error');
      expect(state.status === 'error' && state.error).toBeInstanceOf(NetworkError);
      expect(state).toMatchObject({ error: { failure: 'timeout' } });
      expect(queryClient.getQueryData(['library', 'tracks'])).toBeUndefined();
      expect(cleanup).toHaveBeenCalledTimes(1);
      expect(secureStore.read(SESSION_KEY)).toBeUndefined();
      expect(logs.warnings).toContainEqual(['[auth] sign out failed', { failure: 'timeout' }]);
      unregister();
    });
  });
});
