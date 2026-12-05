import { kindOfStatus } from '@shared/failure';

import type {
  GoTrueAuthErrorLike,
  SignInFailureReason,
  SignUpFailureReason,
  TransientAuthReason,
  UpdatePasswordFailureReason,
} from '@features/account/core/errors';
import type { AuthReasons } from '@features/account/ports/ports';

type ErrorMatch = (error: GoTrueAuthErrorLike) => boolean;

type Rung<R> = readonly [ErrorMatch, R];

const OVER_RATE_LIMIT_CODE = /^over_.*_rate_limit$/;

function isTransportAuthError(error: GoTrueAuthErrorLike): boolean {
  return (
    error.name === 'AuthRetryableFetchError' ||
    error.status === 0 ||
    (typeof error.status === 'number' && kindOfStatus(error.status) === 'server')
  );
}

function isRateLimitedAuthError(error: GoTrueAuthErrorLike): boolean {
  return (
    (typeof error.status === 'number' && kindOfStatus(error.status) === 'rate-limited') ||
    (typeof error.code === 'string' && OVER_RATE_LIMIT_CODE.test(error.code))
  );
}

function isInvalidCredentialsError(error: GoTrueAuthErrorLike): boolean {
  return error.code === 'invalid_credentials';
}

function isUnconfirmedEmailError(error: GoTrueAuthErrorLike): boolean {
  return error.code === 'email_not_confirmed';
}

function isWeakPasswordError(error: GoTrueAuthErrorLike): boolean {
  return error.name === 'AuthWeakPasswordError' || error.code === 'weak_password';
}

function isAlreadyRegisteredError(error: GoTrueAuthErrorLike): boolean {
  return error.code === 'user_already_exists' || error.code === 'email_exists';
}

function isSignupDisabledError(error: GoTrueAuthErrorLike): boolean {
  return error.code === 'signup_disabled';
}

function classify<R extends string = never>(
  error: GoTrueAuthErrorLike,
  rungs: readonly Rung<R>[] = [],
): 'too_many_attempts' | 'network' | R | 'unknown' {
  if (isRateLimitedAuthError(error)) return 'too_many_attempts';
  if (isTransportAuthError(error)) return 'network';
  return rungs.find(([matches]) => matches(error))?.[1] ?? 'unknown';
}

export const goTrueAuthReasons: AuthReasons = {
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
