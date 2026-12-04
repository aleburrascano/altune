import type {
  SignInFailureReason,
  SignUpFailureReason,
  SupabaseAuthErrorLike,
  TransientAuthReason,
  UpdatePasswordFailureReason,
} from '@features/account/core/errors';
import type { AuthIntentResult } from '@features/account/core/authIntent';
import type { AuthLinkIntent } from '@features/account/core/parseAuthLink';

export interface AuthReasons {
  transientReason(error: SupabaseAuthErrorLike): TransientAuthReason;
  signInReason(error: SupabaseAuthErrorLike): SignInFailureReason;
  signUpReason(error: SupabaseAuthErrorLike): SignUpFailureReason;
  updatePasswordReason(error: SupabaseAuthErrorLike): UpdatePasswordFailureReason;
}

export interface AuthPort extends AuthReasons {
  reportSignInFailure(reason: SignInFailureReason): void;
}

export interface AuthSessionResult {
  type: string;
  url?: string;
}

export interface AuthBrowser {
  openAuthSession(url: string, redirectUrl: string): Promise<AuthSessionResult>;
  dismissAuthSession(): void;
}

export type LockoutAction = 'sign-in' | 'reset-request';

export interface LockedOut {
  kind: 'error';
  reason: 'too_many_attempts';
}

export interface AttemptLockout {
  guard<A extends [string, ...unknown[]], R extends { kind: string }>(
    action: LockoutAction,
    attempt: (...args: A) => Promise<R>,
    countsAsFailure: (outcome: R) => boolean,
  ): (...args: A) => Promise<R | LockedOut>;
}

export interface AuthRouter {
  replace(href: '/library' | '/reset-password'): void;
}

export interface AuthIntents {
  complete(intent: AuthLinkIntent, router: AuthRouter): Promise<AuthIntentResult>;
}

export interface LinkEvents {
  initialUrl(): Promise<string | null>;
  subscribeUrl(listener: (url: string) => void): () => void;
}
