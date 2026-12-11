import type { SignInFailureReason } from '@shared/auth';
import { signInReasonOf } from '@shared/auth/adapters/http/signInReason';
import { AuthApiError } from '@shared/auth/core/authTypes';
import { describe, expect, it } from 'vitest';

const STATUS_BAD_REQUEST = 400;
const STATUS_TOO_MANY_REQUESTS = 429;
const STATUS_SERVER_ERROR = 500;
const STATUS_BAD_GATEWAY = 502;

function apiError(status: number | undefined, code: string | undefined): AuthApiError {
  return new AuthApiError('AuthApiError', 'refused', status, code);
}

describe('signInReasonOf', () => {
  it.each<[string, AuthApiError, SignInFailureReason]>([
    [
      'a wrong password',
      apiError(STATUS_BAD_REQUEST, 'invalid_credentials'),
      'invalid_credentials',
    ],
    [
      'an unconfirmed email',
      apiError(STATUS_BAD_REQUEST, 'email_not_confirmed'),
      'email_not_confirmed',
    ],
    ['a 429', apiError(STATUS_TOO_MANY_REQUESTS, undefined), 'too_many_attempts'],
    [
      'an over-rate-limit code on another status',
      apiError(STATUS_BAD_REQUEST, 'over_request_rate_limit'),
      'too_many_attempts',
    ],
    [
      'an email send limit',
      apiError(STATUS_BAD_REQUEST, 'over_email_send_rate_limit'),
      'too_many_attempts',
    ],
    ['a 500', apiError(STATUS_SERVER_ERROR, 'unexpected_failure'), 'network'],
    ['a 502', apiError(STATUS_BAD_GATEWAY, undefined), 'network'],
    [
      'a failed fetch',
      new AuthApiError('AuthRetryableFetchError', 'Failed to fetch', 0, undefined),
      'network',
    ],
    ['a status of zero', apiError(0, undefined), 'network'],
    ['a code it does not know', apiError(STATUS_BAD_REQUEST, 'validation_failed'), 'unknown'],
    ['no status and no code', apiError(undefined, undefined), 'unknown'],
  ])('reads %s as %s', (_label, error, reason) => {
    expect(signInReasonOf(error)).toBe(reason);
  });

  it('never says the credentials are wrong for any failure but invalid_credentials', () => {
    const others = ['validation_failed', 'bad_json', 'user_banned', 'session_expired'];

    for (const code of others) {
      expect(signInReasonOf(apiError(STATUS_BAD_REQUEST, code))).not.toBe('invalid_credentials');
    }
  });
});
