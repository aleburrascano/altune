import { hasProblems, signInFailureText, signInProblems } from '@features/account/core/signIn';
import type { SignInFailureReason } from '@shared/auth';
import { describe, expect, it } from 'vitest';

const REASONS: readonly SignInFailureReason[] = [
  'invalid_credentials',
  'email_not_confirmed',
  'network',
  'too_many_attempts',
  'unknown',
];

describe('the email check in signInProblems', () => {
  it.each(['ada@example.com', '  ada@example.com  ', 'a.b+tag@sub.example.co'])(
    'accepts %j',
    (email) => {
      expect(signInProblems(email, 'x').email).toBeNull();
    },
  );

  it.each(['', 'ada', 'ada@', '@example.com', 'ada@example', 'ada @example.com', 'a@@b.c'])(
    'rejects %j',
    (email) => {
      expect(signInProblems(email, 'x').email).toBe('Enter a valid email address.');
    },
  );
});

describe('signInProblems', () => {
  it('finds no problem in a plausible email and a password', () => {
    const problems = signInProblems('ada@example.com', 'x');

    expect(problems).toEqual({ email: null, password: null });
    expect(hasProblems(problems)).toBe(false);
  });

  it('names each field that is wrong', () => {
    const problems = signInProblems('ada', '');

    expect(problems).toEqual({
      email: 'Enter a valid email address.',
      password: 'Enter your password.',
    });
    expect(hasProblems(problems)).toBe(true);
  });

  it('flags only the password when only the password is missing', () => {
    const problems = signInProblems('ada@example.com', '');

    expect(problems.email).toBeNull();
    expect(hasProblems(problems)).toBe(true);
  });

  it('does not judge a password by its content, only that there is one', () => {
    expect(signInProblems('ada@example.com', ' ').password).toBeNull();
  });
});

describe('signInFailureText', () => {
  it('says the credentials are wrong only for invalid_credentials', () => {
    const saysWrong = REASONS.filter((reason) =>
      signInFailureText(reason).includes('Email or password is incorrect'),
    );

    expect(saysWrong).toEqual(['invalid_credentials']);
  });

  it('gives every reason its own plain sentence', () => {
    const texts = REASONS.map(signInFailureText);

    expect(new Set(texts).size).toBe(REASONS.length);
    for (const text of texts) expect(text.endsWith('.')).toBe(true);
  });
});
