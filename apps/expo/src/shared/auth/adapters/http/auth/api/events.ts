import type {
  AuthApiSession,
  AuthChangeEvent,
  AuthChangeListener,
  Subscription,
} from '@shared/auth/adapters/http/auth/api/types';
import { warn } from '@shared/log';

export interface AuthEvents {
  subscribe(listener: AuthChangeListener): Subscription;
  emit(event: AuthChangeEvent, session: AuthApiSession | null): void;
  notify(
    listener: AuthChangeListener,
    event: AuthChangeEvent,
    session: AuthApiSession | null,
  ): void;
}

function tell(
  listener: AuthChangeListener,
  event: AuthChangeEvent,
  session: AuthApiSession | null,
): void {
  try {
    listener(event, session);
  } catch (error) {
    warn('[auth] an auth state listener threw', error);
  }
}

export function createAuthEvents(): AuthEvents {
  const listeners = new Set<AuthChangeListener>();
  return {
    subscribe(listener) {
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
    emit(event, session) {
      [...listeners].forEach((listener) => tell(listener, event, session));
    },
    notify: tell,
  };
}
