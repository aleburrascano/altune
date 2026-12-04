import { kindOfStatus } from '@shared/failure';

import type {
  SignInFailureReason,
  SignUpFailureReason,
  SupabaseAuthErrorLike,
  TransientAuthReason,
  UpdatePasswordFailureReason,
} from '@features/account/core/errors';
import type { AuthReasons } from '@features/account/ports/ports';

type ErrorMatch = (error: SupabaseAuthErrorLike) => boolean;

type Rung<R> = readonly [ErrorMatch, R];

const OVER_RATE_LIMIT_CODE = /^over_.*_rate_limit$/;

function isTransportAuthError(error: SupabaseAuthErrorLike): boolean {
  return (
    error.name === 'AuthRetryableFetchError' ||
    error.status === 0 ||
    (typeof error.status === 'number' && kindOfStatus(error.status) === 'server')
  );
}

function isRateLimitedAuthError(error: SupabaseAuthErrorLike): boolean {
  return (
    (typeof error.status === 'number' && kindOfStatus(error.status) === 'rate-limited') ||
    (typeof error.code === 'string' && OVER_RATE_LIMIT_CODE.test(error.code))
  );
}

function isInvalidCredentialsError(error: SupabaseAuthErrorLike): boolean {
  return error.code === 'invalid_credentials';
}

function isUnconfirmedEmailError(error: SupabaseAuthErrorLike): boolean {
  return error.code === 'email_not_confirmed';
}

function isWeakPasswordError(error: SupabaseAuthErrorLike): boolean {
  return error.name === 'AuthWeakPasswordError' || error.code === 'weak_password';
}

function isAlreadyRegisteredError(error: SupabaseAuthErrorLike): boolean {
  return error.code === 'user_already_exists' || error.code === 'email_exists';
}

function isSignupDisabledError(error: SupabaseAuthErrorLike): boolean {
  return error.code === 'signup_disabled';
}

function classify<R extends string = never>(
  error: SupabaseAuthErrorLike,
  rungs: readonly Rung<R>[] = [],
): 'too_many_attempts' | 'network' | R | 'unknown' {
  if (isRateLimitedAuthError(error)) return 'too_many_attempts';
  if (isTransportAuthError(error)) return 'network';
  return rungs.find(([matches]) => matches(error))?.[1] ?? 'unknown';
}

export const supabaseAuthReasons: AuthReasons = {
  transientReason: (error): TransientAuthReason => classify(error),
  signInReason: (error): SignInFailureReason =>
    classify(error, [
      [isUnconfirmedEmailError, 'email_not_confirmed'],
      [isInvalidCredentialsError, 'invalid_credentials'],
    ]),
  signUpReason: (error): SignUpFailureReason =>
    classify(error, [
      [isWeakPasswordError, 'weak_password'],
      [isAlreadyRegisteredError, 'already_registered'],
      [isSignupDisabledError, 'signup_disabled'],
    ]),
  updatePasswordReason: (error): UpdatePasswordFailureReason =>
    classify(error, [[isWeakPasswordError, 'weak_password']]),
};
