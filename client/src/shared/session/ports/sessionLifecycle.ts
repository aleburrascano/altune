import type { MutationFunctionContext } from '@tanstack/react-query';

import type { UserId } from '@shared/catalog';

export type SignOutCleanup = () => void | Promise<void>;

export type IdentityListener = (userId: UserId | null) => void;

export interface SessionLifecycleDeps {
  warn: (message: string) => void;
}

export interface SessionLifecycle {
  currentSessionEpoch: () => number;
  isSameSession: (epoch: number | undefined) => boolean;
  onSignOut: (cleanup: SignOutCleanup) => () => void;
  runSignOutCleanups: () => void;
  onIdentityChange: (listener: IdentityListener) => () => void;
  notifyIdentityChange: (userId: UserId | null) => void;
  hasSignedInUser: () => boolean;
  primeSignedInState: (state: 'signed-in' | 'signed-out') => void;
  pinStartingSession: (run: MutationFunctionContext) => number;
  startingSessionOf: (run: MutationFunctionContext) => number | undefined;
}
