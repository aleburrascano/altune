import type { Session } from '@testing/typedDoubles';
import { installFetch, instanceOrFail, rawUser } from '@testing/typedDoubles';
import { seedTestUserSession } from '@testing/signInTestUser';
import { testLifecycle } from '@testing/test/services';
import { QueryClient, useQueryClient } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { ApiError } from '@shared/apiClient';
import { useSession, useSignOut } from '@shared/auth';
import { discoveryKeys, useAppMutation } from '@shared/query';

import { makeWrapper } from '@testing/makeWrapper';
import { ObservedQueryClient } from '@testing/observedQueryClient';
import { scriptedAuth, type ScriptedAuth } from '@testing/scriptedAuth';
import { retryOptionsWithJitter } from '@testing/retryOptions';
import { clearSearchHistoryMutation } from '@features/search/core/clearHistory';
import { httpSearchHistoryPort } from '@testing/test/api';
import { flushPromises } from '@testing/flushPromises';

function useClear(retryOptions: Parameters<typeof clearSearchHistoryMutation>[2]['retryOptions']) {
  return useAppMutation(
    clearSearchHistoryMutation(useQueryClient(), httpSearchHistoryPort, {
      action: 'settings.clear_search_history',
      retryOptions,
      session: testLifecycle,
    }),
  );
}
const RETRY_BACKOFF_BASE_MS = 1_000;
const HALF = 2;
const THREE_QUARTERS_NUMERATOR = 3;
const QUARTERS = 4;
const MS_PER_SECOND = 1_000;
const SESSION_TTL_SECONDS = 3600;

const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const CLEAR = 'DELETE /v1/discovery/search-history';
const CLEARED = { status: 204 };
const ATTEMPT_AND_ONE_RETRY = 2;
const BAD_GATEWAY = {
  status: 502,
  json: { error: { code: 'bad_gateway', message: 'bad gateway' } },
};
const BAD_REQUEST = { status: 400, json: { error: { code: 'bad_request', message: 'boom' } } };

interface WireRequest {
  method: string;
  path: string;
  headers: Record<string, string>;
}

function clearRequests(): WireRequest[] {
  return __http.requests.filter((r: WireRequest) => `${r.method} ${r.path}` === CLEAR);
}

const retryOptions = retryOptionsWithJitter();

function signedIn() {
  seedTestUserSession();
}

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function holdResponses() {
  const gate = deferred<void>();
  installFetch((url: string, init?: RequestInit) => {
    const response = fakeFetch(url, init);
    return gate.promise.then(() => response);
  });
  return gate.resolve;
}

afterEach(() => {
  global.fetch = fakeFetch;
});

describe('useClearSearchHistory racing an in-flight history fetch', () => {
  beforeEach(() => {
    signedIn();
  });

  it('keeps the cleared list when a pre-clear fetch resolves after the optimistic clear', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const beforeClear = { items: [{ query: 'old search' }] };
    queryClient.setQueryData(discoveryKeys.history, beforeClear);
    const staleFetch = deferred<typeof beforeClear>();
    void queryClient
      .fetchQuery({ queryKey: discoveryKeys.history, queryFn: () => staleFetch.promise })
      .catch(() => undefined);
    __http.replyOnce(CLEAR, CLEARED);

    const hook = renderHook(() => useClear(retryOptions), {
      wrapper: makeWrapper(queryClient),
    });
    act(() => {
      hook.result.current.mutate();
    });
    await waitFor(() => expect(hook.result.current.isSuccess).toBe(true));

    await act(async () => {
      staleFetch.resolve(beforeClear);
      await staleFetch.promise;
      await flushPromises();
    });

    expect(clearRequests()).toHaveLength(1);
    expect(queryClient.getQueryData(discoveryKeys.history)).toEqual({ items: [] });
    hook.unmount();
  });
});

describe('useClearSearchHistory when the clear fails', () => {
  beforeEach(() => {
    signedIn();
  });

  it('keeps the history items when the delete and the refetch both fail', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const items = [{ query: 'first' }, { query: 'second' }];
    queryClient.setQueryData(discoveryKeys.history, { items });
    queryClient.setQueryDefaults(discoveryKeys.history, {
      queryFn: () => Promise.reject(new Error('refetch failed')),
    });
    __http.reply(CLEAR, BAD_REQUEST);

    const hook = renderHook(() => useClear(retryOptions), {
      wrapper: makeWrapper(queryClient),
    });
    act(() => {
      hook.result.current.mutate();
    });
    await waitFor(() => expect(hook.result.current.isError).toBe(true));
    await act(async () => {
      await flushPromises();
    });

    expect(clearRequests()).toHaveLength(1);
    expect(queryClient.getQueryData(discoveryKeys.history)).toEqual({ items });
    hook.unmount();
  });
});

describe('settings mutations retry transient failures', () => {
  function renderClear() {
    const hook = renderHook(() => useClear(retryOptions), {
      wrapper: makeWrapper(new QueryClient()),
    });
    act(() => {
      hook.result.current.mutate();
    });
    return hook;
  }

  beforeEach(() => {
    jest.useFakeTimers();
    signedIn();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('retries a 502 on clear-history and settles as success', async () => {
    __http.replyOnce(CLEAR, BAD_GATEWAY);
    __http.replyOnce(CLEAR, CLEARED);

    const hook = renderClear();
    await act(async () => {
      await jest.advanceTimersByTimeAsync(RETRY_BACKOFF_BASE_MS);
    });

    await waitFor(() => expect(hook.result.current.isSuccess).toBe(true));
    expect(clearRequests()).toHaveLength(ATTEMPT_AND_ONE_RETRY);
    hook.unmount();
  });

  it('does not retry a permanent 4xx on clear-history', async () => {
    __http.reply(CLEAR, BAD_REQUEST);

    const hook = renderClear();

    await waitFor(() => expect(hook.result.current.isError).toBe(true));
    expect(hook.result.current.error).toBeInstanceOf(ApiError);
    expect(instanceOrFail(hook.result.current.error, ApiError).status).toBe(BAD_REQUEST.status);
    expect(clearRequests()).toHaveLength(1);
    hook.unmount();
  });
});

describe('the jittered retry backoff', () => {
  const jitterSamples = [
    { sample: 0, dueMs: RETRY_BACKOFF_BASE_MS / HALF },
    { sample: 0.5, dueMs: (RETRY_BACKOFF_BASE_MS * THREE_QUARTERS_NUMERATOR) / QUARTERS },
  ];

  async function elapse(ms: number) {
    await act(async () => {
      await jest.advanceTimersByTimeAsync(ms);
    });
  }

  beforeEach(() => {
    jest.useFakeTimers();
    signedIn();
    __http.reply(CLEAR, BAD_GATEWAY);
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  describe('clear-history spreads its retry over the jittered backoff', () => {
    it.each(jitterSamples)(
      'reattempts at $dueMs ms when the jitter sample is $sample',
      async ({ sample, dueMs }) => {
        const queryClient = new QueryClient();
        const hook = renderHook(() => useClear(retryOptionsWithJitter(sample)), {
          wrapper: makeWrapper(queryClient),
        });
        act(() => {
          hook.result.current.mutate();
        });

        await elapse(dueMs - 1);
        expect(clearRequests()).toHaveLength(1);

        await elapse(1);
        expect(clearRequests()).toHaveLength(ATTEMPT_AND_ONE_RETRY);

        hook.unmount();
        queryClient.clear();
      },
    );
  });
});

describe('settings mutations racing a sign-out', () => {
  const USER_A = rawUser({ id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' });
  const USER_B = rawUser({ id: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb' });

  function sessionFor(user: Session['user'], token: string): Session {
    return {
      access_token: token,
      refresh_token: `${token}-refresh`,
      expires_at: Math.floor(Date.now() / MS_PER_SECOND) + SESSION_TTL_SECONDS,
      expires_in: SESSION_TTL_SECONDS,
      token_type: 'bearer',
      user,
    };
  }

  let auth: ScriptedAuth;

  async function bootAsUserA(queryClient: QueryClient) {
    auth = scriptedAuth(sessionFor(USER_A, 'token-a'), () => {
      auth.emit('SIGNED_OUT', null);
      return { error: null };
    });
    const session = renderHook(() => useSession(), {
      wrapper: makeWrapper(queryClient, auth.appAuth),
    });
    await waitFor(() => expect(session.result.current.status).toBe('signed-in'));
    return session;
  }

  async function signOutThenSignInAsUserB(queryClient: QueryClient): Promise<void> {
    const signOut = renderHook(() => useSignOut(), {
      wrapper: makeWrapper(queryClient, auth.appAuth),
    });
    await act(async () => {
      await signOut.result.current.signOut();
    });
    signOut.unmount();
    auth.switchTo(sessionFor(USER_B, 'token-b'));
  }

  function isInvalidated(queryClient: QueryClient, key: readonly unknown[]): boolean | undefined {
    return queryClient.getQueryState(key)?.isInvalidated;
  }

  afterEach(() => {
    jest.useRealTimers();
  });

  it("a failed clear-history A started does not invalidate B's search history", async () => {
    const queryClient = new ObservedQueryClient();
    const session = await bootAsUserA(queryClient);
    __http.replyOnce(CLEAR, BAD_REQUEST);
    const release = holdResponses();

    const clear = renderHook(() => useClear(retryOptions), {
      wrapper: makeWrapper(queryClient),
    });
    act(() => {
      clear.result.current.mutate();
    });
    await waitFor(() => expect(clearRequests()).toHaveLength(1));
    clear.unmount();

    await signOutThenSignInAsUserB(queryClient);
    const historyOfB = { items: [{ query: 'b searched this' }] };
    queryClient.setQueryData(discoveryKeys.history, historyOfB);
    queryClient.invalidated.length = 0;

    await act(async () => {
      release();
      await flushPromises();
    });
    await act(async () => {
      await flushPromises();
    });

    expect(queryClient.invalidated).toEqual([]);
    expect(isInvalidated(queryClient, discoveryKeys.history)).toBe(false);
    expect(queryClient.getQueryData(discoveryKeys.history)).toEqual(historyOfB);

    session.unmount();
  });

  it("does not reattempt A's clear-history once B is the signed-in user", async () => {
    jest.useFakeTimers();
    const queryClient = new QueryClient();
    const session = await bootAsUserA(queryClient);
    __http.reply(CLEAR, BAD_GATEWAY);

    const clear = renderHook(() => useClear(retryOptions), {
      wrapper: makeWrapper(queryClient),
    });
    act(() => {
      clear.result.current.mutate();
    });
    await waitFor(() => expect(clearRequests()).toHaveLength(1));
    clear.unmount();

    await signOutThenSignInAsUserB(queryClient);
    await act(async () => {
      await jest.advanceTimersByTimeAsync(RETRY_BACKOFF_BASE_MS);
    });

    expect(clearRequests().map((r) => r.headers.Authorization)).toEqual(['Bearer token-a']);

    session.unmount();
  });

  it('within one session the clear-history cache effects still apply', async () => {
    const queryClient = new QueryClient();
    const session = await bootAsUserA(queryClient);
    __http.reply(CLEAR, BAD_REQUEST);
    queryClient.setQueryData(discoveryKeys.history, { items: [{ query: 'a' }] });

    const hooks = renderHook(() => ({ clear: useClear(retryOptions) }), {
      wrapper: makeWrapper(queryClient),
    });
    act(() => {
      hooks.result.current.clear.mutate();
    });

    await waitFor(() => expect(isInvalidated(queryClient, discoveryKeys.history)).toBe(true));
    expect(hooks.result.current.clear.isError).toBe(true);

    hooks.unmount();
    session.unmount();
  });
});
