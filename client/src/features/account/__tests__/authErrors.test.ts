import { supabaseAuthReasons } from '@features/account/adapters/supabase/authErrors';

describe('supabaseAuthReasons: the outside system names the failure, this adapter names the reason', () => {
  it('reports rate limiting ahead of transport when an error is both', () => {
    const error = { status: 429, name: 'AuthRetryableFetchError' };

    expect(supabaseAuthReasons.transientReason(error)).toBe('too_many_attempts');
  });

  it.each([[{ name: 'AuthRetryableFetchError' }], [{ status: 0 }], [{ status: 503 }]])(
    'reports transport failure %p as network',
    (error) => {
      expect(supabaseAuthReasons.transientReason(error)).toBe('network');
    },
  );

  it('reports an over_*_rate_limit code as too many attempts', () => {
    expect(supabaseAuthReasons.transientReason({ code: 'over_email_send_rate_limit' })).toBe(
      'too_many_attempts',
    );
  });

  it('reports transport ahead of the action reasons', () => {
    const error = { status: 503, code: 'weak_password' };

    expect(supabaseAuthReasons.signUpReason(error)).toBe('network');
    expect(supabaseAuthReasons.updatePasswordReason(error)).toBe('network');
  });

  it.each([
    [{ status: 400, code: 'email_not_confirmed' }, 'email_not_confirmed'],
    [{ status: 400, code: 'invalid_credentials' }, 'invalid_credentials'],
    [{ status: 400, code: 'something_else' }, 'unknown'],
  ] as const)('names the sign-in failure %p as %s', (error, reason) => {
    expect(supabaseAuthReasons.signInReason(error)).toBe(reason);
  });

  it.each([
    [{ status: 422, code: 'weak_password' }, 'weak_password'],
    [{ status: 422, name: 'AuthWeakPasswordError' }, 'weak_password'],
    [{ status: 422, code: 'user_already_exists' }, 'already_registered'],
    [{ status: 422, code: 'email_exists' }, 'already_registered'],
    [{ status: 422, code: 'signup_disabled' }, 'signup_disabled'],
    [{ status: 422, code: 'invalid_credentials' }, 'unknown'],
  ] as const)('names the sign-up failure %p as %s', (error, reason) => {
    expect(supabaseAuthReasons.signUpReason(error)).toBe(reason);
  });

  it.each([
    [{ status: 422, code: 'weak_password' }, 'weak_password'],
    [{ status: 422, code: 'signup_disabled' }, 'unknown'],
  ] as const)('names the password-update failure %p as %s', (error, reason) => {
    expect(supabaseAuthReasons.updatePasswordReason(error)).toBe(reason);
  });

  it('gives a failure with no matching reason the unknown reason', () => {
    expect(supabaseAuthReasons.transientReason({ status: 400 })).toBe('unknown');
    expect(supabaseAuthReasons.signInReason({ status: 400 })).toBe('unknown');
  });
});
