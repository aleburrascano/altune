import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { ApiError, NetworkError, isSessionFetchFailure } from '@shared/failure';

import { withinAuthDeadline } from '@shared/auth/core/authDeadline';
import type { AuthSource } from '@shared/auth/ports/authSource';
import { useAuthServices } from '@shared/auth/view/AuthProvider';
import { forgetPreviousUsersLocalData } from '@shared/auth/view/userLocalData';
import { useSessionLifecycle } from '@shared/session';
import { warn } from '@shared/log';

export type SignOutResult =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'ok' }
  | { status: 'error'; error: unknown };

function asSignOutFailure(error: unknown): unknown {
  if (isSessionFetchFailure(error)) {
    return new NetworkError('transport', 'sign-out could not reach the auth server');
  }
  const status =
    typeof error === 'object' && error !== null && 'status' in error ? error.status : null;
  if (typeof status !== 'number' || status === 0) return error;
  return new ApiError(status, `sign-out was refused with ${status}`);
}

interface StatusFailureFields {
  status: number;
}

interface KindFailureFields {
  failure: string;
}

type FailureFields = StatusFailureFields | KindFailureFields;

function signOutFailureFields(cause: unknown): FailureFields {
  if (cause instanceof ApiError) return { status: cause.status };
  if (cause instanceof NetworkError) return { failure: cause.failure };
  return { failure: 'unknown' };
}

function signOutFailed(error: unknown): SignOutResult {
  const cause = asSignOutFailure(error);
  warn('[auth] sign out failed', signOutFailureFields(cause));
  return { status: 'error', error: cause };
}

async function endLocalSession(source: AuthSource): Promise<void> {
  await source
    .clearPersistedSession()
    .catch((error: unknown) =>
      warn('[auth] clearing persisted session failed', signOutFailureFields(error)),
    );
  await withinAuthDeadline(source.signOut({ scope: 'local' }), 'sign-out-local').catch(
    (error: unknown) => warn('[auth] local sign out failed', signOutFailureFields(error)),
  );
}

export function useSignOut() {
  const queryClient = useQueryClient();
  const lifecycle = useSessionLifecycle();
  const { source, expiry } = useAuthServices();
  const [state, setState] = useState<SignOutResult>({ status: 'idle' });

  async function failSignOut(error: unknown): Promise<void> {
    await endLocalSession(source);
    forgetPreviousUsersLocalData(queryClient, lifecycle, expiry);
    setState(signOutFailed(error));
  }

  async function signOut(): Promise<void> {
    setState({ status: 'loading' });
    try {
      const { error } = await withinAuthDeadline(source.signOut(), 'sign-out');
      if (Boolean(error)) {
        await failSignOut(error);
        return;
      }
      forgetPreviousUsersLocalData(queryClient, lifecycle, expiry);
      setState({ status: 'ok' });
    } catch (error) {
      await failSignOut(error);
    }
  }

  return { state, signOut };
}
