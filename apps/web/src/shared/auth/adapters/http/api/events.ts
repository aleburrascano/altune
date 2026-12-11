import type { AuthChangeEvent, AuthChangeListener, AuthSession } from '@shared/auth/core/authTypes';
import { warn } from '@shared/log';

export interface AuthEvents {
  subscribe(listener: AuthChangeListener): () => void;
  emit(event: AuthChangeEvent, session: AuthSession | null): void;
  notify(listener: AuthChangeListener, event: AuthChangeEvent, session: AuthSession | null): void;
}

function tell(
  listener: AuthChangeListener,
  event: AuthChangeEvent,
  session: AuthSession | null,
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
      return () => {
        listeners.delete(listener);
      };
    },
    emit(event, session) {
      [...listeners].forEach((listener) => {
        tell(listener, event, session);
      });
    },
    notify: tell,
  };
}
