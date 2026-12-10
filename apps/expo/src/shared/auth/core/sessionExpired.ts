import type { SessionLifecycle } from '@shared/session';

export interface CredentialStamp {
  readonly epoch: number;
  readonly renewal: number;
}

export interface SessionExpiry {
  stampCredentials: () => CredentialStamp;
  markSessionExpired: (sentWith?: CredentialStamp) => void;
  clearSessionExpired: () => void;
  renewSessionCredentials: () => void;
  getSessionExpired: () => boolean;
  subscribeSessionExpired: (listener: () => void) => () => void;
}

export function createSessionExpiry(
  session: Pick<SessionLifecycle, 'currentSessionEpoch' | 'isSameSession'>,
): SessionExpiry {
  let expired = false;
  let renewal = 0;
  const listeners = new Set<() => void>();

  function emit(): void {
    for (const listener of listeners) listener();
  }

  function stampCredentials(): CredentialStamp {
    return { epoch: session.currentSessionEpoch(), renewal };
  }

  function holdsCurrentCredentials(stamp: CredentialStamp): boolean {
    return session.isSameSession(stamp.epoch) && stamp.renewal === renewal;
  }

  function clearSessionExpired(): void {
    if (!expired) return;
    expired = false;
    emit();
  }

  return {
    stampCredentials,
    markSessionExpired(sentWith = stampCredentials()) {
      if (expired || !holdsCurrentCredentials(sentWith)) return;
      expired = true;
      emit();
    },
    clearSessionExpired,
    renewSessionCredentials() {
      renewal += 1;
      clearSessionExpired();
    },
    getSessionExpired: () => expired,
    subscribeSessionExpired(listener) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
}
