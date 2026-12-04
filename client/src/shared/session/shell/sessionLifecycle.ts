import type { MutationFunctionContext } from '@tanstack/react-query';

import type {
  IdentityListener,
  SessionLifecycle,
  SessionLifecycleDeps,
  SignOutCleanup,
} from '@shared/session/ports/sessionLifecycle';

type SignedInState = 'unknown' | 'signed-in' | 'signed-out';

const MAX_MESSAGE_LENGTH = 120;

export function createSessionLifecycle({ warn }: SessionLifecycleDeps): SessionLifecycle {
  let sessionEpoch = 0;
  let signedInState: SignedInState = 'unknown';
  const cleanups = new Set<SignOutCleanup>();
  const identityListeners = new Set<IdentityListener>();
  const startingSession = new WeakMap<MutationFunctionContext, number>();

  function warnCleanupFailed(error: unknown): void {
    const name = error instanceof Error ? error.name : 'non-Error';
    const message = error instanceof Error ? error.message.slice(0, MAX_MESSAGE_LENGTH) : '';
    warn(`[session] sign-out cleanup failed: ${name} ${message}`.trimEnd());
  }

  return {
    currentSessionEpoch: () => sessionEpoch,
    isSameSession: (epoch) => epoch === sessionEpoch,
    onSignOut(cleanup) {
      cleanups.add(cleanup);
      return () => {
        cleanups.delete(cleanup);
      };
    },
    runSignOutCleanups() {
      sessionEpoch += 1;
      for (const cleanup of cleanups) {
        try {
          void Promise.resolve(cleanup()).catch(warnCleanupFailed);
        } catch (error) {
          warnCleanupFailed(error);
        }
      }
    },
    onIdentityChange(listener) {
      identityListeners.add(listener);
      return () => {
        identityListeners.delete(listener);
      };
    },
    notifyIdentityChange(userId) {
      for (const listener of identityListeners) listener(userId);
      signedInState = userId !== null ? 'signed-in' : 'signed-out';
    },
    hasSignedInUser: () => signedInState === 'signed-in',
    primeSignedInState(state) {
      if (signedInState === 'unknown') signedInState = state;
    },
    pinStartingSession(run) {
      startingSession.set(run, sessionEpoch);
      return sessionEpoch;
    },
    startingSessionOf: (run) => startingSession.get(run),
  };
}
