import type { ReactNode } from 'react';
import { rawSession } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import type { Session } from '@testing/typedDoubles';

import { createAppAuth, useSession, type AppAuth } from '@shared/auth';
import { warn } from '@shared/log';
import {
  getSessionExpired,
  markSessionExpired,
  onIdentityChange,
  onSignOut,
  replaceTestTelemetry,
  testDevice,
  testLifecycle,
  TestServices,
} from '@testing/test/services';
import { testAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import {
  createAppTelemetry,
  createOutboxStore,
  type OutboxStore,
  type Telemetry,
} from '@shared/telemetry';
import { authClientOver } from '@testing/fakeAuthClient';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';
import '@testing/fakes/offline/testOffline';
import { readPinnedOwner } from '@testing/fakes/offline/pinnedOwner';

type AuthListener = (event: string, session: Session | null) => void;

const USER_ID = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa';
const OUTBOX_UNREACHABLE = new Error('outbox target unreachable');

function sessionFor(userId: string): Session {
  return rawSession({ access_token: 't', refresh_token: 'r', user: { id: userId } });
}

interface WrapperProps {
  children: ReactNode;
}

function hasSignedInUser() {
  return testLifecycle.hasSignedInUser();
}

let appAuth: AppAuth;

function wrapper({ children }: WrapperProps) {
  const client = new QueryClient();
  return (
    <TestServices auth={appAuth}>
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    </TestServices>
  );
}

function ignoreAuthEvent(): void {}

function signedOutAtBoot() {
  let emit: AuthListener = ignoreAuthEvent;
  appAuth = createAppAuth(
    authClientOver({
      getSession: jest.fn().mockResolvedValue({ data: { session: null } }),
      onAuthStateChange: jest.fn((listener: AuthListener) => {
        emit = listener;
        return { data: { subscription: { unsubscribe: jest.fn() } } };
      }),
    }),
  );
  return { emit: (event: string, session: Session | null) => emit(event, session) };
}

async function signIn(auth: ReturnType<typeof signedOutAtBoot>) {
  const { result } = renderHook(() => useSession(), { wrapper });
  await waitFor(() => expect(result.current.status).toBe('signed-out'));
  act(() => {
    auth.emit('SIGNED_IN', sessionFor(USER_ID));
  });
  await waitFor(() => expect(result.current.status).toBe('signed-in'));
  return result;
}

interface FollowingTelemetry {
  store: OutboxStore;
  telemetry: Telemetry;
}

function followingTelemetry(): FollowingTelemetry {
  const store = createOutboxStore(createMemoryFileStore(), { warn });
  function send(): Promise<void> {
    return Promise.reject(OUTBOX_UNREACHABLE);
  }
  const telemetry = createAppTelemetry({
    store,
    send,
    session: testLifecycle,
    appState: testAppState,
    appVersion: testDevice.appVersion,
  });
  replaceTestTelemetry(telemetry);
  telemetry.followSignedInUser();
  return { store, telemetry };
}

describe('identity change wiring on the real modules', () => {
  it('tells identity listeners before it flags signed-in, and downloads and the outbox follow the user', async () => {
    const { store: outbox, telemetry } = followingTelemetry();
    const events: string[] = [];
    onSignOut(() => {
      events.push('forget');
    });
    onIdentityChange((id) => events.push(`identity:${String(id)}:${String(hasSignedInUser())}`));

    await signIn(signedOutAtBoot());

    expect(events).toEqual(['identity:null:false', 'forget', `identity:${USER_ID}:false`]);
    expect(hasSignedInUser()).toBe(true);
    expect(readPinnedOwner()).toBe(USER_ID);
    await telemetry.enqueueCritical({ type: 'library_add' });
    expect(outbox.load().map((entry) => entry.owner_user_id)).toEqual([USER_ID]);
  });

  it('clears the session-expired flag when the identity changes to signed out', async () => {
    followingTelemetry();
    const auth = signedOutAtBoot();
    await signIn(auth);
    markSessionExpired();
    expect(getSessionExpired()).toBe(true);

    act(() => {
      auth.emit('SIGNED_OUT', null);
    });

    await waitFor(() => expect(getSessionExpired()).toBe(false));
  });
});
