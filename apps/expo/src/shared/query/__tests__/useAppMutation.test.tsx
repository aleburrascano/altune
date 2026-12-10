import React from 'react';
import { asTrackId } from '@shared/catalog';
import { isCancelledError, QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react-native';

import { ApiError, NetworkError } from '@shared/failure';
import { guardedMutationOptions } from '@shared/session';
import type { WireSchemas } from '@shared/wire';
import {
  runSignOutCleanups,
  testLifecycle,
  testTelemetry,
  TestServices,
} from '@testing/test/services';
import { signInTestUser } from '@testing/signInTestUser';
import { parseJson } from '@testing/typedDoubles';

import {
  appMutationCache,
  appQueryCache,
  useAppMutation,
  useOptimisticMutation,
} from '@shared/query';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const SERVICE_UNAVAILABLE = 503;

interface SentRequest {
  path: string;
  body: string;
}
interface WrapperProps {
  children: React.ReactNode;
}
type SentEvent = Pick<WireSchemas['ClientEventRequest'], 'correlation_id'> & {
  type: string;
  payload: Record<string, unknown>;
};

beforeEach(async () => {
  await signInTestUser();
  __http.reply(EVENT_ROUTES, { status: 202 });
});

async function sentEvents(type: string): Promise<SentEvent[]> {
  await act(async () => {
    await flushPromises();
  });
  const requests: SentRequest[] = __http.requests;
  return requests
    .filter((request) => isEventPath(request.path))
    .map((request): SentEvent => parseJson<SentEvent>(request.body))
    .filter((event) => event.type === type);
}

async function userActions(): Promise<Record<string, unknown>[]> {
  const events = await sentEvents('user_action');
  return events.map(({ correlation_id, payload: { session_id: _session, ...rest } }) =>
    correlation_id === undefined ? rest : { ...rest, correlation_id },
  );
}

interface ClientErrorSummary {
  source: unknown;
  message: unknown;
}

async function clientErrors(): Promise<ClientErrorSummary[]> {
  const events = await sentEvents('client_error');
  return events.map(({ payload }) => ({ source: payload.source, message: payload.message }));
}

function newClient(): QueryClient {
  return new QueryClient({
    queryCache: appQueryCache(testTelemetry.reportClientError),
    mutationCache: appMutationCache(testTelemetry.reportClientError),
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
}

function render<T>(queryClient: QueryClient, hook: () => T) {
  function wrapper({ children }: WrapperProps) {
    return (
      <TestServices>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </TestServices>
    );
  }
  return renderHook(hook, { wrapper });
}

async function settle(run: () => Promise<unknown>): Promise<void> {
  await act(async () => {
    await run().catch(() => undefined);
  });
}

describe('useAppMutation()', () => {
  it('records one succeeded user_action with the track id, then runs the caller onSuccess', async () => {
    const onSuccess = jest.fn();
    const { result } = render(newClient(), () =>
      useAppMutation({
        action: 'demo.save',
        mutationFn: async (id: string) => id,
        trackIdOf: (id) => asTrackId(id),
        onSuccess,
      }),
    );
    await settle(() => result.current.mutateAsync('t1'));
    expect(await userActions()).toEqual([
      { action: 'demo.save', outcome: 'succeeded', track_id: 't1' },
    ]);
    expect(onSuccess).toHaveBeenCalledTimes(1);
  });

  it('records one failed user_action with status and correlation id, then runs the caller onError', async () => {
    const onError = jest.fn();
    const { result } = render(newClient(), () =>
      useAppMutation({
        action: 'demo.save',
        mutationFn: async (_: void) => {
          throw new ApiError(SERVICE_UNAVAILABLE, 'unavailable', 'internal', 'corr-1');
        },
        onError,
      }),
    );
    await settle(() => result.current.mutateAsync());
    expect(await userActions()).toEqual([
      {
        action: 'demo.save',
        outcome: 'failed',
        status: 503,
        correlation_id: 'corr-1',
        error: 'unavailable',
      },
    ]);
    expect(onError).toHaveBeenCalledTimes(1);
  });

  it('records a failed action without status for a non-API error', async () => {
    const { result } = render(newClient(), () =>
      useAppMutation({
        action: 'demo.save',
        mutationFn: async (_: void) => {
          throw new NetworkError('timeout', 'slow', 'corr-2');
        },
      }),
    );
    await settle(() => result.current.mutateAsync());
    expect(await userActions()).toEqual([
      { action: 'demo.save', outcome: 'failed', correlation_id: 'corr-2', error: 'slow' },
    ]);
  });

  it('records the status of API errors only, not of another error that carries one', async () => {
    const authFailure = Object.assign(new Error('invalid login'), { status: 400 });
    const { result } = render(newClient(), () =>
      useAppMutation({
        action: 'demo.signIn',
        mutationFn: async (_: void) => {
          throw authFailure;
        },
      }),
    );
    await settle(() => result.current.mutateAsync());
    expect(await userActions()).toEqual([
      { action: 'demo.signIn', outcome: 'failed', error: 'invalid login' },
    ]);
  });

  it('records nothing for a mutation fenced by sign-out', async () => {
    const { result } = render(newClient(), () =>
      useAppMutation({
        action: 'demo.fenced',
        ...guardedMutationOptions(testLifecycle, {
          mutationFn: async (_: void) => 'ok',
          onMutate: () => {
            runSignOutCleanups();
            return {};
          },
        }),
      }),
    );
    await settle(() => result.current.mutateAsync());
    expect(await userActions()).toEqual([]);
  });
});

describe('useOptimisticMutation() when its optimistic write throws', () => {
  it('fails with that error and leaves no stray error behind', async () => {
    const stray: unknown[] = [];
    function recordStray(reason: unknown): void {
      stray.push(reason);
    }
    process.on('unhandledRejection', recordStray);
    try {
      const queryClient = newClient();
      queryClient.setQueryData(['n'], 1);
      const { result } = render(queryClient, () =>
        useOptimisticMutation({
          action: 'demo.broken',
          queryKey: ['n'],
          mutationFn: async (_: void) => 1,
          applyOptimistic: (): number => {
            throw new Error('bad write');
          },
          revertOptimistic: (current: number) => current,
        }),
      );
      let failure: unknown;
      await settle(() =>
        result.current.mutateAsync().catch((error: unknown) => {
          failure = error;
        }),
      );
      await act(async () => {
        await flushPromises();
      });

      expect(failure).toMatchObject({ message: 'bad write' });
      expect(stray).toEqual([]);
    } finally {
      process.off('unhandledRejection', recordStray);
    }
  });
});

describe('appMutationCache() and appQueryCache()', () => {
  it('reports a failed mutation as source mutation', async () => {
    const boom = new Error('boom');
    const { result } = render(newClient(), () =>
      useAppMutation({
        action: 'demo.save',
        mutationFn: async (_: void) => {
          throw boom;
        },
      }),
    );
    await settle(() => result.current.mutateAsync());
    expect(await clientErrors()).toEqual([{ source: 'mutation', message: 'boom' }]);
  });

  it('reports a failed query as source query', async () => {
    const boom = new Error('nope');
    const queryClient = newClient();
    await queryClient
      .fetchQuery({
        queryKey: ['q'],
        queryFn: async () => {
          throw boom;
        },
      })
      .catch(() => undefined);
    expect(await clientErrors()).toEqual([{ source: 'query', message: 'nope' }]);
  });

  it('skips a cancelled query', async () => {
    const queryClient = newClient();
    const pending = queryClient
      .fetchQuery({
        queryKey: ['slow'],
        queryFn: ({ signal }) =>
          new Promise((_, reject) => {
            signal.addEventListener('abort', () => reject(new Error('aborted')));
          }),
      })
      .catch((error: unknown) => error);
    await queryClient.cancelQueries({ queryKey: ['slow'] });
    expect(isCancelledError(await pending)).toBe(true);
    expect(await clientErrors()).toEqual([]);
  });

  it('skips a query cancelled without a revert, which React Query hands to the cache as an error', async () => {
    const queryClient = newClient();
    const pending = queryClient
      .fetchQuery({
        queryKey: ['slow'],
        queryFn: ({ signal }) =>
          new Promise((_, reject) => {
            signal.addEventListener('abort', () => reject(new Error('aborted')));
          }),
      })
      .catch((error: unknown) => error);
    await queryClient.cancelQueries({ queryKey: ['slow'] }, { revert: false });
    expect(isCancelledError(await pending)).toBe(true);
    expect(await clientErrors()).toEqual([]);
  });

  it('skips a SessionEndedError from guardedMutationOptions', async () => {
    const { result } = render(newClient(), () =>
      useAppMutation({
        action: 'demo.fenced',
        ...guardedMutationOptions(testLifecycle, {
          mutationFn: async (_: void) => 'ok',
          onMutate: () => {
            runSignOutCleanups();
            return {};
          },
        }),
      }),
    );
    await settle(() => result.current.mutateAsync());
    expect(await clientErrors()).toEqual([]);
  });

  it('skips a SessionEndedError from useOptimisticMutation and records no user_action', async () => {
    const queryClient = newClient();
    queryClient.setQueryData(['n'], 1);
    const { result } = render(queryClient, () =>
      useOptimisticMutation({
        action: 'demo.optimistic',
        queryKey: ['n'],
        mutationFn: async (_: void) => {
          return 1;
        },
        applyOptimistic: (previous: number) => {
          runSignOutCleanups();
          return previous + 1;
        },
        revertOptimistic: (current: number) => current,
      }),
    );
    await settle(() => result.current.mutateAsync());
    expect(await clientErrors()).toEqual([]);
    expect(await userActions()).toEqual([]);
  });
});
