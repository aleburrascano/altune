import { useEffect, useState } from 'react';
import type { AuthSession } from '@shared/auth/core/authTypes';
import { useAuthSource } from '@shared/auth/view/AuthProvider';
import { warn } from '@shared/log';

export type SessionState =
  | { readonly status: 'loading' }
  | { readonly status: 'signed-in'; readonly session: AuthSession }
  | { readonly status: 'signed-out' };

function stateOf(session: AuthSession | null): SessionState {
  return session === null ? { status: 'signed-out' } : { status: 'signed-in', session };
}

export function useSession(): SessionState {
  const source = useAuthSource();
  const [state, setState] = useState<SessionState>({ status: 'loading' });

  useEffect(() => {
    let active = true;

    function apply(session: AuthSession | null): void {
      if (active) setState(stateOf(session));
    }

    source
      .getSession()
      .then((read) => {
        apply(read.session);
      })
      .catch((error: unknown) => {
        warn('[auth] getSession failed at boot', error);
        apply(null);
      });
    const unsubscribe = source.onAuthStateChange((_event, session) => {
      apply(session);
    });

    return () => {
      active = false;
      unsubscribe();
    };
  }, [source]);

  return state;
}
