import { useEffect, useRef, useState } from 'react';

import { userIdOrNull, type UserId } from '@shared/catalog';
import { useQueryClient } from '@tanstack/react-query';

import { isSessionFetchFailure } from '@shared/failure';
import { useSessionLifecycle } from '@shared/session';

import type { AuthSession, AuthUser } from '@shared/auth/ports/authSource';
import { useAuthServices } from '@shared/auth/view/AuthProvider';
import { forgetPreviousUsersLocalData } from '@shared/auth/view/userLocalData';
import { warn } from '@shared/log';

export type SessionState =
  | { status: 'loading' }
  | { status: 'signed-in'; session: AuthSession }
  | { status: 'signed-out' };

function incomingUserId(incoming: AuthSession | null): string | undefined {
  const user: AuthUser | undefined = incoming?.user;
  return user?.id;
}

function renewsTheSignedInUser(
  event: string,
  incoming: AuthSession | null,
  signedInUserId: UserId | null,
): boolean {
  return (
    event === 'TOKEN_REFRESHED' &&
    signedInUserId !== null &&
    incomingUserId(incoming) === signedInUserId
  );
}

export function useSession(): SessionState {
  const [state, setState] = useState<SessionState>({ status: 'loading' });
  const queryClient = useQueryClient();
  const lifecycle = useSessionLifecycle();
  const { source, expiry } = useAuthServices();
  const seededRef = useRef(false);
  const userIdRef = useRef<UserId | null>(null);

  useEffect(() => {
    let active = true;

    function apply(incoming: AuthSession | null): void {
      if (!active) return;
      const session = incoming?.user != null ? incoming : null;
      const userId = userIdOrNull(session?.user.id);
      if (seededRef.current && userIdRef.current !== userId) {
        forgetPreviousUsersLocalData(queryClient, lifecycle, expiry);
      }
      lifecycle.notifyIdentityChange(userId);
      seededRef.current = true;
      userIdRef.current = userId;
      setState(session ? { status: 'signed-in', session } : { status: 'signed-out' });
    }

    void source
      .getSession()
      .then(({ data: sessionRead }) => {
        apply(sessionRead.session);
      })
      .catch((error: unknown) => {
        warn('[auth] getSession failed at boot', error);
        if (isSessionFetchFailure(error)) return;
        if (!seededRef.current) apply(null);
      });

    const {
      data: { subscription },
    } = source.onAuthStateChange((event, session) => {
      if (active && renewsTheSignedInUser(event, session, userIdRef.current)) {
        expiry.renewSessionCredentials();
      }
      apply(session);
    });

    return () => {
      active = false;
      subscription.unsubscribe();
    };
  }, [queryClient, lifecycle, source, expiry]);

  return state;
}
