import { authErrorText, type AuthErrorReason } from '@features/account/core/errors';

const GENERIC = "Couldn't sign you in. Please try again.";
const NETWORK_ERROR_COPY = "Can't reach the server. Check your connection and try again.";
const INVALID_SIGN_IN_COPY = 'Email or password is incorrect.';
const EMAIL_NOT_CONFIRMED_COPY =
  'Confirm your email first. Check your inbox for the confirmation link.';
const TOO_MANY_ATTEMPTS_COPY = 'Too many attempts. Wait a moment and try again.';
const SIGNUP_DISABLED_COPY = 'Sign-ups are closed on staging.';

describe('authErrorText: the reasons that need their own words', () => {
  it('explains an unreachable server rather than blaming the credentials', () => {
    expect(authErrorText('network', GENERIC)).toBe(NETWORK_ERROR_COPY);
  });

  it('explains the local lockout rather than blaming the credentials', () => {
    expect(authErrorText('too_many_attempts', GENERIC)).toBe(TOO_MANY_ATTEMPTS_COPY);
  });

  it('accuses the credentials only where that is what failed', () => {
    expect(authErrorText('invalid_credentials', GENERIC)).toBe(INVALID_SIGN_IN_COPY);
  });

  it('asks an unconfirmed user for the inbox rather than the password', () => {
    expect(authErrorText('email_not_confirmed', GENERIC)).toBe(EMAIL_NOT_CONFIRMED_COPY);
  });

  it('says sign-ups are closed rather than blaming the person', () => {
    expect(authErrorText('signup_disabled', GENERIC)).toBe(SIGNUP_DISABLED_COPY);
    expect(SIGNUP_DISABLED_COPY).toBe('Sign-ups are closed on staging.');
  });

  it('falls back to the caller-supplied copy for every other reason', () => {
    const others: AuthErrorReason[] = ['unknown', 'weak_password', 'already_registered'];

    expect(others.map((reason) => authErrorText(reason, GENERIC))).toEqual(
      others.map(() => GENERIC),
    );
  });
});
