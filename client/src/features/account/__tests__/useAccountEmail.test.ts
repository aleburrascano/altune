import { rawSession } from '@testing/typedDoubles';

import { accountEmail } from '@features/account/core/accountEmail';

describe('accountEmail', () => {
  function signedIn(email: string | undefined) {
    return {
      status: 'signed-in' as const,
      session: rawSession({ user: { email } }),
    };
  }

  it('is the signed-in user email', () => {
    expect(accountEmail(signedIn('me@example.com'))).toBe('me@example.com');
  });

  it('is empty when the user has no email or nobody is signed in', () => {
    expect(accountEmail(signedIn(undefined))).toBe('');
    expect(accountEmail({ status: 'loading' })).toBe('');
    expect(accountEmail({ status: 'signed-out' })).toBe('');
  });
});
