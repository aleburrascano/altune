import type { UserId } from '@shared/catalog';
import { warn } from '@shared/log';

let sessionEpoch = 0;

export function currentSessionEpoch(): number {
  return sessionEpoch;
}

export function isSameSession(epoch: number | undefined): boolean {
  return epoch === sessionEpoch;
}

function bumpSessionEpoch(): void {
  sessionEpoch += 1;
}

export type SignOutCleanup = () => void | Promise<void>;

export type IdentityListener = (userId: UserId | null) => void;

const cleanups = new Set<SignOutCleanup>();
type SignedInState = 'unknown' | 'signed-in' | 'signed-out';

let signedInState: SignedInState = 'unknown';

export function onSignOut(cleanup: SignOutCleanup): () => void {
  cleanups.add(cleanup);
  return () => {
    cleanups.delete(cleanup);
  };
}

const identityListeners = new Set<IdentityListener>();

export function onIdentityChange(listener: IdentityListener): () => void {
  identityListeners.add(listener);
  return () => {
    identityListeners.delete(listener);
  };
}

export function notifyIdentityChange(userId: UserId | null): void {
  for (const listener of identityListeners) listener(userId);
  setSignedInUser(userId !== null);
}

export function runSignOutCleanups(): void {
  bumpSessionEpoch();
  for (const cleanup of cleanups) {
    try {
      void Promise.resolve(cleanup()).catch(warnCleanupFailed);
    } catch (error) {
      warnCleanupFailed(error);
    }
  }
}

const MAX_MESSAGE_LENGTH = 120;

function warnCleanupFailed(error: unknown): void {
  const name = error instanceof Error ? error.name : 'non-Error';
  const message = error instanceof Error ? error.message.slice(0, MAX_MESSAGE_LENGTH) : '';
  warn(`[session] sign-out cleanup failed: ${name} ${message}`.trimEnd());
}

export function hasSignedInUser(): boolean {
  return signedInState === 'signed-in';
}

function setSignedInUser(isSignedIn: boolean): void {
  signedInState = isSignedIn ? 'signed-in' : 'signed-out';
}

export function primeSignedInState(isSignedIn: boolean): void {
  if (signedInState === 'unknown') setSignedInUser(isSignedIn);
}
