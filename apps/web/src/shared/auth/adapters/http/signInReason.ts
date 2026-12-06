import { kindOfStatus } from '@shared/failure';
import type { AuthApiError, SignInFailureReason } from '@shared/auth/core/authTypes';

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

export function signInReasonOf(error: AuthApiError): SignInFailureReason {
  if (isRateLimited(error)) return 'too_many_attempts';
  if (isTransport(error)) return 'network';
  if (error.code === 'email_not_confirmed') return 'email_not_confirmed';
  if (error.code === 'invalid_credentials') return 'invalid_credentials';
  return 'unknown';
}
