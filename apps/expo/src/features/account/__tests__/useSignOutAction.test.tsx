import type { ReactElement, ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { rawSession } from '@testing/typedDoubles';
import { TestServices } from '@testing/test/services';
import { scriptedAuth, type ScriptedAuth, type SignOutOutcome } from '@testing/scriptedAuth';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';

import { useSignOutAction } from '@features/account/view/useSignOutAction';

describe('useSignOutAction', () => {
  const unreachableAuthServer = {
    name: 'AuthRetryableFetchError',
    message: 'Network request failed',
    status: 0,
  };
  const refusedSession = { name: 'AuthApiError', message: 'invalid_grant', status: 401 };
  const brokenAuthServer = { name: 'AuthApiError', message: 'unexpected_failure', status: 503 };

  let logs: RecordedLogs;
  let outcome: SignOutOutcome;
  let signOutCalls: number;
  let auth: ScriptedAuth;

  beforeEach(() => {
    signOutCalls = 0;
    outcome = () => ({ error: null });
    auth = scriptedAuth(rawSession({ access_token: 'tok' }), () => {
      signOutCalls += 1;
      return outcome();
    });
    logs = recordLogs();
  });

  interface WrapperProps {
    children: ReactNode;
  }

  function wrapper({ children }: WrapperProps): ReactElement {
    return (
      <TestServices auth={auth.appAuth}>
        <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
      </TestServices>
    );
  }

  function renderAction() {
    return renderHook(() => useSignOutAction(), { wrapper });
  }

  it('offers an idle row with its own confirm and the log-out icon', () => {
    const { result } = renderAction();

    expect(result.current.key).toBe('sign-out');
    expect(result.current.row).toEqual({
      testID: 'settings-sign-out',
      label: 'Sign out',
      disabled: false,
    });
    expect(result.current.confirm.testID).toBe('settings-confirm-sign-out');
    expect(result.current.icon).toBeDefined();
  });

  it.each([
    [
      'the auth server cannot be reached',
      () => {
        outcome = () => ({ error: unreachableAuthServer });
      },
      'Check your connection and try again.',
      { failure: 'transport' },
    ],
    [
      'the session is already refused',
      () => {
        outcome = () => ({ error: refusedSession });
      },
      'Your session has expired. Sign in again, then retry.',
      { status: 401 },
    ],
    [
      'the auth server is broken',
      () => {
        outcome = () => ({ error: brokenAuthServer });
      },
      'Something went wrong on our end. Please try again.',
      { status: 503 },
    ],
    [
      'signOut() throws something unrecognised',
      () => {
        outcome = () => {
          throw new Error('boom');
        };
      },
      'Something went wrong. Please try again.',
      { failure: 'unknown' },
    ],
  ] as const)(
    'marks the row Failed with copy for the cause and logs it when %s',
    async (_label, arrange, expectedDetail, expectedLogFields) => {
      arrange();
      const { result } = renderAction();
      expect(result.current.row.status).toBeUndefined();

      act(() => result.current.confirm.onConfirm());

      await waitFor(() =>
        expect(result.current.row.status).toEqual({ label: 'Failed', tone: 'danger' }),
      );
      expect(result.current.row.detail).toBe(expectedDetail);
      expect(logs.warnings).toContainEqual(['[auth] sign out failed', expectedLogFields]);
    },
  );

  it('keeps the auth server message out of the logged line', async () => {
    outcome = () => ({ error: refusedSession });
    const { result } = renderAction();

    act(() => result.current.confirm.onConfirm());

    await waitFor(() => expect(result.current.row.status?.label).toBe('Failed'));
    expect(logs.warnings).toHaveLength(1);
    expect(JSON.stringify(logs.warnings)).not.toContain('invalid_grant');
  });

  it('leaves the row enabled so the user can retry after a failure', async () => {
    outcome = () => {
      throw new Error('network request failed');
    };
    const { result } = renderAction();

    act(() => result.current.confirm.onConfirm());

    await waitFor(() => expect(result.current.row.status?.label).toBe('Failed'));
    expect(result.current.row.disabled).toBe(false);
  });

  it('shows no failure and logs nothing when sign-out succeeds', async () => {
    const { result } = renderAction();

    act(() => result.current.confirm.onConfirm());

    await waitFor(() => expect(signOutCalls).toBe(1));
    expect(result.current.row.status).toBeUndefined();
    expect(logs.warnings).toEqual([]);
  });
});
