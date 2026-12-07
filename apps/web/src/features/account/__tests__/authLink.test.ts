import { describe, expect, it } from 'vitest';
import { credentialKeyOf, linkIntentOf } from '@features/account/core/authLink';

const LONGER_THAN_ANY_LINK = 5000;

describe('linkIntentOf', () => {
  it('reads an OAuth code from the query', () => {
    expect(linkIntentOf('oauth', '?code=abc', '')).toEqual({ kind: 'oauth', code: 'abc' });
  });

  it('reads an OAuth code from the fragment too', () => {
    expect(linkIntentOf('oauth', '', '#code=abc')).toEqual({ kind: 'oauth', code: 'abc' });
  });

  it('reads a recovery token hash and its type', () => {
    expect(linkIntentOf('recovery', '?token_hash=h1&type=recovery', '')).toEqual({
      kind: 'recovery',
      type: 'recovery',
      tokenHash: 'h1',
    });
  });

  it.each(['signup', 'email'])('lets a confirm link carry the %s type', (type) => {
    expect(linkIntentOf('confirm', `?token_hash=h1&type=${type}`, '')).toMatchObject({
      kind: 'confirm',
      type,
    });
  });

  it.each([
    ['an OAuth link with no code', 'oauth', '', 'no_spendable_credential'],
    ['an OAuth link with an empty code', 'oauth', '?code=', 'no_spendable_credential'],
    ['a recovery link with no token hash', 'recovery', '?type=recovery', 'no_spendable_credential'],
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
});

describe('credentialKeyOf', () => {
  it('names the credential a link spends, and none for a refused link', () => {
    expect(credentialKeyOf({ kind: 'oauth', code: 'abc' })).toBe('code:abc');
    expect(credentialKeyOf({ kind: 'recovery', type: 'recovery', tokenHash: 'h1' })).toBe(
      'token_hash:h1',
    );
    expect(credentialKeyOf({ kind: 'invalid', cause: 'no_spendable_credential' })).toBeNull();
  });
});
