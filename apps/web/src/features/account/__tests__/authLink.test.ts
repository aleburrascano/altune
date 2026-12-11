import { credentialKeyOf, linkFailureText, linkIntentOf } from '@features/account/core/authLink';
import { describe, expect, it } from 'vitest';

const LONGER_THAN_ANY_LINK = 5000;

describe('linkIntentOf', () => {
  it.each(['oauth', 'confirm', 'recovery'] as const)(
    'reads the auth code the server redirects an %s link with',
    (kind) => {
      expect(linkIntentOf(kind, '?code=abc', '')).toEqual({
        kind: 'code',
        flow: kind,
        code: 'abc',
      });
    },
  );

  it('reads an auth code from the fragment too', () => {
    expect(linkIntentOf('oauth', '', '#code=abc')).toEqual({
      kind: 'code',
      flow: 'oauth',
      code: 'abc',
    });
  });

  it('prefers the auth code over a token hash on a link that has both', () => {
    expect(linkIntentOf('recovery', '?code=abc&token_hash=h1&type=recovery', '')).toEqual({
      kind: 'code',
      flow: 'recovery',
      code: 'abc',
    });
  });

  it('still reads a recovery token hash and its type when there is no code', () => {
    expect(linkIntentOf('recovery', '?token_hash=h1&type=recovery', '')).toEqual({
      kind: 'hash',
      flow: 'recovery',
      type: 'recovery',
      tokenHash: 'h1',
    });
  });

  it.each(['signup', 'email'])('lets a confirm link carry the %s type', (type) => {
    expect(linkIntentOf('confirm', `?token_hash=h1&type=${type}`, '')).toMatchObject({
      kind: 'hash',
      flow: 'confirm',
      type,
    });
  });

  it.each([
    ['an OAuth link with no code', 'oauth', '', 'no_spendable_credential'],
    ['an OAuth link with an empty code', 'oauth', '?code=', 'no_spendable_credential'],
    [
      'a recovery link with nothing to spend',
      'recovery',
      '?type=recovery',
      'no_spendable_credential',
    ],
    [
      'a recovery link of the signup type',
      'recovery',
      '?token_hash=h&type=signup',
      'otp_type_not_allowed_for_path',
    ],
    [
      'a confirm link of the recovery type',
      'confirm',
      '?token_hash=h&type=recovery',
      'otp_type_not_allowed_for_path',
    ],
    ['a confirm link with no type', 'confirm', '?token_hash=h', 'otp_type_not_allowed_for_path'],
  ] as const)('refuses %s', (_label, kind, search, cause) => {
    expect(linkIntentOf(kind, search, '')).toEqual({ kind: 'invalid', cause });
  });

  it('ignores a link longer than any real one', () => {
    const long = `?code=${'a'.repeat(LONGER_THAN_ANY_LINK)}`;

    expect(linkIntentOf('oauth', long, '')).toEqual({
      kind: 'invalid',
      cause: 'no_spendable_credential',
    });
  });

  it('reads the error the server redirected with, ahead of any code', () => {
    expect(
      linkIntentOf(
        'oauth',
        '?code=abc&error=access_denied&error_code=signup_disabled&error_description=Signups+not+allowed',
        '',
      ),
    ).toEqual({
      kind: 'refused',
      errorCode: 'signup_disabled',
      description: 'Signups not allowed',
    });
  });

  it('reads an error that arrives in the fragment', () => {
    expect(linkIntentOf('confirm', '', '#error=access_denied&error_description=Nope')).toEqual({
      kind: 'refused',
      errorCode: 'access_denied',
      description: 'Nope',
    });
  });
});

describe('credentialKeyOf', () => {
  it('names the credential a link spends, and none for a refused link', () => {
    expect(credentialKeyOf({ kind: 'code', flow: 'oauth', code: 'abc' })).toBe('code:abc');
    expect(
      credentialKeyOf({ kind: 'hash', flow: 'recovery', type: 'recovery', tokenHash: 'h1' }),
    ).toBe('token_hash:h1');
    expect(credentialKeyOf({ kind: 'invalid', cause: 'no_spendable_credential' })).toBeNull();
    expect(
      credentialKeyOf({ kind: 'refused', errorCode: 'access_denied', description: null }),
    ).toBeNull();
  });
});

describe('linkFailureText', () => {
  const INVALID = { kind: 'invalid', cause: 'no_spendable_credential' } as const;

  it('says the link may have expired or been used for a link the server did not accept', () => {
    expect(linkFailureText(INVALID, 'refused')).toContain('expired or already been used');
  });

  it('says the server could not be reached, whatever the link was', () => {
    expect(linkFailureText(INVALID, 'unreachable')).toContain('could not reach the server');
  });

  it('words a closed sign-up and an expired link by their error code', () => {
    const closed = { kind: 'refused', errorCode: 'signup_disabled', description: 'x' } as const;
    const expired = { kind: 'refused', errorCode: 'otp_expired', description: 'x' } as const;

    expect(linkFailureText(closed, 'refused')).toBe('Sign-ups are closed right now.');
    expect(linkFailureText(expired, 'refused')).toContain('has expired');
  });

  it('shows the description the server gave for any other error, cut to a sensible length', () => {
    const refused = {
      kind: 'refused',
      errorCode: 'bad_oauth_state',
      description: `State is bad ${'x'.repeat(LONGER_THAN_ANY_LINK)}`,
    } as const;

    const text = linkFailureText(refused, 'refused');

    expect(text).toContain('State is bad');
    expect(text.length).toBeLessThan(LONGER_THAN_ANY_LINK);
  });

  it('falls back to the general sentence when the server gave no description', () => {
    const refused = { kind: 'refused', errorCode: 'access_denied', description: null } as const;

    expect(linkFailureText(refused, 'refused')).toContain('expired or already been used');
  });
});
