import React from 'react';
import { rawUser } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, act } from '@testing-library/react-native';
import fc from 'fast-check';
import type { AuthChangeEvent, Session } from '@testing/typedDoubles';

import { testOffline } from '@testing/fakes/offline/testOffline';

import { createAppAuth, useSession, type AppAuth } from '@shared/auth';
import { TestServices } from '@testing/test/services';
import { authClientOver } from '@testing/fakeAuthClient';

const { pinnedStore } = testOffline;

type Listener = (event: AuthChangeEvent, session: Session | null) => void;

function installAuth() {
  let listener: Listener | null = null;

  const appAuth = createAppAuth(
    authClientOver({
      onAuthStateChange: (cb: Listener) => {
        listener = cb;
        return { data: { subscription: { unsubscribe: jest.fn() } } };
      },
      getSession: () => new Promise<never>(() => {}),
    }),
  );

  return {
    appAuth,
    emit(event: AuthChangeEvent, session: Session | null): void {
      if (!listener) throw new Error('onAuthStateChange was never subscribed to');
      listener(event, session);
    },
  };
}

function makeSession(userId: string): Session {
  return {
    access_token: `token-${userId}`,
    refresh_token: `refresh-${userId}`,
    expires_in: 3600,
    token_type: 'bearer',
    user: rawUser({ id: userId }),
  };
}

interface WrapperProps {
  children: React.ReactNode;
}

function makeWrapper(queryClient: QueryClient, appAuth: AppAuth) {
  return function Wrapper({ children }: WrapperProps) {
    return (
      <TestServices auth={appAuth}>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </TestServices>
    );
  };
}

const SENTINEL_KEY = ['sentinel'];
const idArb = fc.constantFrom('a', 'b', 'c');
const emissionArb = fc.option(idArb, { nil: null });

function driveSequenceAndAssertLaw(sequence: (string | null)[]): void {
  const auth = installAuth();
  const queryClient = new QueryClient();
  const { unmount } = renderHook(() => useSession(), {
    wrapper: makeWrapper(queryClient, auth.appAuth),
  });

  let previous: string | null | undefined;
  for (const emission of sequence) {
    queryClient.setQueryData(SENTINEL_KEY, 'present');

    act(() => {
      auth.emit('SIGNED_IN', emission === null ? null : makeSession(emission));
    });

    const wiped = queryClient.getQueryData(SENTINEL_KEY) === undefined;
    const expectedWipe = previous !== undefined && previous !== emission;
    expect(wiped).toBe(expectedWipe);
    previous = emission;
  }

  unmount();
}

beforeEach(() => {
  jest.clearAllMocks();
  pinnedStore.setState({ entries: {}, queue: [], isWorking: false });
});

describe('law: the local-data wipe runs exactly once per adjacent distinct pair, never on the first, never on a repeat', () => {
  it('holds for a random sequence of session emissions, checked after every step', () => {
    fc.assert(
      fc.property(fc.array(emissionArb, { maxLength: 10 }), (sequence) => {
        driveSequenceAndAssertLaw(sequence);
      }),
      { numRuns: 100 },
    );
  });

  it.each<[string, (string | null)[]]>([
    ['empty sequence', []],
    ['single signed-in observation never wipes', ['a']],
    ['single signed-out observation never wipes', [null]],
    ['immediate repeat never wipes', ['a', 'a']],
    ['immediate distinct pair wipes once', ['a', 'b']],
    ['alternating users wipes on every step after the first', ['a', 'b', 'a', 'b']],
    ['sign-in, sign-out, sign back in as someone else', ['a', null, 'b']],
    ['three repeats in a row wipes zero times', ['a', 'a', 'a']],
  ])('worked example: %s', (_label, sequence) => {
    driveSequenceAndAssertLaw(sequence);
  });
});
