import { AUTH_ERROR, kindOfStatus } from '@shared/failure';
import type {
  AuthApiError,
  SignInFailureReason,
  SignUpFailureReason,
  TransientFailureReason,
  UpdatePasswordFailureReason,
} from '@shared/auth/core/authTypes';

const OVER_RATE_LIMIT_CODE = /^over_.*_rate_limit$/;
const UNREACHABLE_STATUS = 0;

function isRateLimited(error: AuthApiError): boolean {
  return (
    (error.status !== undefined && kindOfStatus(error.status) === 'rate-limited') ||
    (error.code !== undefined && OVER_RATE_LIMIT_CODE.test(error.code))
  );
}

function isTransport(error: AuthApiError): boolean {
  return (
    error.name === 'AuthRetryableFetchError' ||
    error.status === UNREACHABLE_STATUS ||
    (error.status !== undefined && kindOfStatus(error.status) === 'server')
  );
}

export function transientReasonOf(error: AuthApiError): TransientFailureReason {
  if (isRateLimited(error)) return 'too_many_attempts';
  if (isTransport(error)) return 'network';
  return 'unknown';
}

export function signUpReasonOf(error: AuthApiError): SignUpFailureReason {
  const transient = transientReasonOf(error);
  if (transient !== 'unknown') return transient;
  if (error.code === AUTH_ERROR.weakPassword) return 'weak_password';
  if (error.code === AUTH_ERROR.userAlreadyExists || error.code === AUTH_ERROR.emailExists) {
    return 'already_registered';
  }
  if (error.code === AUTH_ERROR.signupDisabled) return 'signup_disabled';
  return 'unknown';
}

export function updatePasswordReasonOf(error: AuthApiError): UpdatePasswordFailureReason {
  const transient = transientReasonOf(error);
  if (transient === 'unknown' && error.code === AUTH_ERROR.weakPassword) return 'weak_password';
  return transient;
}

export function signInReasonOf(error: AuthApiError): SignInFailureReason {
  const transient = transientReasonOf(error);
  if (transient !== 'unknown') return transient;
  if (error.code === AUTH_ERROR.emailNotConfirmed) return 'email_not_confirmed';
  if (error.code === AUTH_ERROR.invalidCredentials) return 'invalid_credentials';
  return 'unknown';
}
