import type { AuthChangeEvent, Session } from '@testing/typedDoubles';
import { act } from '@testing-library/react-native';

import { createAppAuth, type AppAuth } from '@shared/auth';
import { authClientOver } from '@testing/fakeAuthClient';
import { routeTestApiThrough } from '@testing/test/services';

type AuthListener = (event: AuthChangeEvent, session: Session | null) => void;
export type SignOutOutcome = () => { error: { message: string; status: number } | null };

export interface ScriptedAuth {
  readonly appAuth: AppAuth;
  switchTo(session: Session): void;
  emit(event: AuthChangeEvent, session: Session | null): void;
}

export function scriptedAuth(
  initial: Session | null,
  signOut: SignOutOutcome = () => ({ error: null }),
): ScriptedAuth {
  let current = initial;
  const listeners = new Set<AuthListener>();
  const appAuth = createAppAuth(
    authClientOver({
      getSession: async () => ({ data: { session: current }, error: null }),
      onAuthStateChange: (listener: AuthListener) => {
        listeners.add(listener);
        return {
          data: {
            subscription: {
              unsubscribe: () => {
                listeners.delete(listener);
              },
            },
          },
        };
      },
      signOut: async () => signOut(),
    }),
  );
  routeTestApiThrough(appAuth.auth);
  function emit(event: AuthChangeEvent, session: Session | null): void {
    act(() => {
      listeners.forEach((listener) => listener(event, session));
    });
  }
  return {
    appAuth,
    emit,
    switchTo(session) {
      current = session;
      emit('SIGNED_IN', session);
    },
  };
}
