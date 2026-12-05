import type { Session } from '@testing/typedDoubles';
import { installFetch, instanceOrFail, rawUser } from '@testing/typedDoubles';
import { seedTestUserSession } from '@testing/signInTestUser';
import { QueryClient } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { LONG_REQUEST_TIMEOUT_MS } from '@shared/apiConfig';
import { ContractError, NetworkError } from '@shared/failure';
import { useSession, useSignOut } from '@shared/auth';
import { detailKeys, libraryKeys } from '@shared/query';

import { makeWrapper } from '@testing/makeWrapper';
import { ObservedQueryClient } from '@testing/observedQueryClient';
import { scriptedAuth, type ScriptedAuth } from '@testing/scriptedAuth';
import { retryOptionsWithJitter } from '@testing/retryOptions';
import { useBackfillFeatured } from '@features/settings/view/useBackfillFeatured';
import { flushPromises } from '@testing/flushPromises';

const RETRY_BACKOFF_BASE_MS = 1_000;
const RETRY_BACKOFF_CAP_MS = 30_000;

const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const BACKFILL = 'POST /v1/tracks/featured-backfill';
const ATTEMPT_AND_ONE_RETRY = 2;
const BAD_GATEWAY = {
  status: 502,
  json: { error: { code: 'bad_gateway', message: 'bad gateway' } },
};

interface WireRequest {
  method: string;
  path: string;
  query: string;
}

function page(over: object) {
  return { scanned: 0, updated: 0, truncated: false, next_offset: 0, ...over };
}

function backfillQueries(): string[] {
  return __http.requests
    .filter((r: WireRequest) => `${r.method} ${r.path}` === BACKFILL)
    .map((r: WireRequest) => r.query);
}

const retryOptions = retryOptionsWithJitter();

function signedIn() {
  seedTestUserSession();
}

function deferred() {
  let resolve!: () => void;
  const promise = new Promise<void>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

function holdResponses(when: (url: string) => boolean) {
  const gate = deferred();
  installFetch((url: string, init?: RequestInit) => {
    const response = fakeFetch(url, init);
    return when(String(url)) ? gate.promise.then(() => response) : response;
  });
  return gate.resolve;
}

afterEach(() => {
  global.fetch = fakeFetch;
});

describe('settings mutations retry transient failures', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    signedIn();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('retries a 502 on backfill and settles as success', async () => {
    __http.replyOnce(BACKFILL, BAD_GATEWAY);
    __http.replyOnce(BACKFILL, { json: page({ scanned: 2, updated: 1 }) });

    const hook = renderHook(() => useBackfillFeatured(retryOptions), {
      wrapper: makeWrapper(new QueryClient()),
    });
    act(() => {
      hook.result.current.mutate();
    });
    await act(async () => {
      await jest.advanceTimersByTimeAsync(RETRY_BACKOFF_BASE_MS);
    });

    await waitFor(() => expect(hook.result.current.isSuccess).toBe(true));
    expect(hook.result.current.data).toMatchObject({ scanned: 2, updated: 1 });
    expect(__http.countFor(BACKFILL)).toBe(ATTEMPT_AND_ONE_RETRY);
    hook.unmount();
  });
});

const HALF_FACTOR = 0.5;
const THREE_QUARTERS_FACTOR = 0.75;
const MS_PER_SECOND = 1000;
const SESSION_LIFETIME_SECONDS = 3600;

describe('the jittered retry backoff', () => {
  const jitterSamples = [
    { sample: 0, dueMs: RETRY_BACKOFF_BASE_MS * HALF_FACTOR },
    { sample: 0.5, dueMs: RETRY_BACKOFF_BASE_MS * THREE_QUARTERS_FACTOR },
  ];

  async function elapse(ms: number) {
    await act(async () => {
      await jest.advanceTimersByTimeAsync(ms);
    });
  }

  beforeEach(() => {
    jest.useFakeTimers();
    signedIn();
    __http.reply(BACKFILL, BAD_GATEWAY);
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  describe('backfill spreads its retry over the jittered backoff', () => {
    it.each(jitterSamples)(
      'reattempts at $dueMs ms when the jitter sample is $sample',
      async ({ sample, dueMs }) => {
        const queryClient = new QueryClient();
        const hook = renderHook(() => useBackfillFeatured(retryOptionsWithJitter(sample)), {
          wrapper: makeWrapper(queryClient),
        });
        act(() => {
          hook.result.current.mutate();
        });

        await elapse(dueMs - 1);
        expect(__http.countFor(BACKFILL)).toBe(1);

        await elapse(1);
        expect(__http.countFor(BACKFILL)).toBe(ATTEMPT_AND_ONE_RETRY);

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
      expires_at: Math.floor(Date.now() / MS_PER_SECOND) + SESSION_LIFETIME_SECONDS,
      expires_in: SESSION_LIFETIME_SECONDS,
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

  it("a backfill A started does not invalidate B's library cache when it resolves after the switch", async () => {
    const queryClient = new ObservedQueryClient();
    const session = await bootAsUserA(queryClient);
    __http.replyOnce(BACKFILL, { json: page({ scanned: 10, updated: 3, next_offset: 10 }) });
    const release = holdResponses(() => true);

    const backfill = renderHook(() => useBackfillFeatured(retryOptions), {
      wrapper: makeWrapper(queryClient),
    });
    act(() => {
      backfill.result.current.mutate();
    });
    await waitFor(() => expect(__http.countFor(BACKFILL)).toBe(1));
    backfill.unmount();

    await signOutThenSignInAsUserB(queryClient);
    const tracksKey = [...libraryKeys.tracksPrefix, 'b'];
    const featuringKey = [...libraryKeys.featuringPrefix, 'b'];
    const albumKey = [...detailKeys.albumTracksPrefix, 'b'];
    queryClient.setQueryData(tracksKey, ['track-of-b']);
    queryClient.setQueryData(featuringKey, ['featuring-of-b']);
    queryClient.setQueryData(albumKey, ['album-track-of-b']);
    queryClient.invalidated.length = 0;

    await act(async () => {
      release();
      await flushPromises();
    });
    await act(async () => {
      await flushPromises();
    });

    expect(queryClient.invalidated).toEqual([]);
    expect(isInvalidated(queryClient, tracksKey)).toBe(false);
    expect(isInvalidated(queryClient, featuringKey)).toBe(false);
    expect(isInvalidated(queryClient, albumKey)).toBe(false);
    expect(queryClient.getQueryData(tracksKey)).toEqual(['track-of-b']);

    session.unmount();
  });
});

describe('a finished backfill', () => {
  beforeEach(() => {
    signedIn();
  });

  it('marks the cached library tracks stale within the same session', async () => {
    const queryClient = new QueryClient();
    __http.reply(BACKFILL, { json: page({ scanned: 1, updated: 1 }) });
    const tracksKey = [...libraryKeys.tracksPrefix, 'a'];
    queryClient.setQueryData(tracksKey, ['track-of-a']);

    const hook = renderHook(() => useBackfillFeatured(retryOptions), {
      wrapper: makeWrapper(queryClient),
    });
    act(() => {
      hook.result.current.mutate();
    });

    await waitFor(() => expect(queryClient.getQueryState(tracksKey)?.isInvalidated).toBe(true));
    hook.unmount();
  });
});

describe('backfill over a library larger than one server call', () => {
  beforeEach(() => {
    signedIn();
  });

  it('follows next_offset until the server stops truncating and sums the counts', async () => {
    __http.replyOnce(BACKFILL, {
      json: page({ scanned: 10000, updated: 3, truncated: true, next_offset: 10000 }),
    });
    __http.replyOnce(BACKFILL, { json: page({ scanned: 40, updated: 1 }) });
    const releaseSecond = holdResponses((url) => url.includes('offset='));

    const hook = renderHook(() => useBackfillFeatured(retryOptions), {
      wrapper: makeWrapper(new QueryClient()),
    });
    act(() => {
      hook.result.current.mutate();
    });

    await waitFor(() => expect(backfillQueries()).toEqual(['', 'offset=10000']));
    expect(hook.result.current.status).toBe('pending');

    await act(async () => {
      releaseSecond();
    });
    await waitFor(() => expect(hook.result.current.isSuccess).toBe(true));
    expect(hook.result.current.data).toMatchObject({ scanned: 10040, updated: 4 });
    hook.unmount();
  });

  it('fails instead of looping when next_offset does not advance', async () => {
    __http.reply(BACKFILL, { json: page({ scanned: 5, truncated: true, next_offset: 0 }) });

    const hook = renderHook(() => useBackfillFeatured(retryOptions), {
      wrapper: makeWrapper(new QueryClient()),
    });
    act(() => {
      hook.result.current.mutate();
    });

    await waitFor(() => expect(hook.result.current.isError).toBe(true));
    expect(hook.result.current.error).toBeInstanceOf(ContractError);
    expect(__http.countFor(BACKFILL)).toBe(1);
    hook.unmount();
  });

  it('does not re-POST after a client timeout', async () => {
    jest.useFakeTimers();
    __http.hang(BACKFILL);

    const hook = renderHook(() => useBackfillFeatured(retryOptions), {
      wrapper: makeWrapper(new QueryClient()),
    });
    act(() => {
      hook.result.current.mutate();
    });
    await act(async () => {
      await jest.advanceTimersByTimeAsync(LONG_REQUEST_TIMEOUT_MS + RETRY_BACKOFF_CAP_MS);
    });

    expect(hook.result.current.isError).toBe(true);
    expect(hook.result.current.error).toBeInstanceOf(NetworkError);
    expect(instanceOrFail(hook.result.current.error, NetworkError).failure).toBe('timeout');
    expect(__http.countFor(BACKFILL)).toBe(1);
    hook.unmount();
    jest.useRealTimers();
  });
});
