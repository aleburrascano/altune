import { emailProblem, newPasswordProblems } from '@features/account/core/validation';
import { describe, expect, it } from 'vitest';

const STRONG = 'Correct-horse-1';

describe('emailProblem', () => {
  it.each(['ada@example.com', ' ada@example.com ', 'a.b+c@sub.example.co'])(
    'accepts %j',
    (email) => {
      expect(emailProblem(email)).toBeNull();
    },
  );

  it.each(['', 'ada', 'ada@', '@example.com', 'ada@example', 'a b@example.com'])(
    'rejects %j',
    (email) => {
      expect(emailProblem(email)).toBe('Enter a valid email address.');
    },
  );
});

describe('newPasswordProblems', () => {
  it('accepts a password with every kind of character that is confirmed', () => {
    expect(newPasswordProblems(STRONG, STRONG)).toEqual({ password: null, confirm: null });
  });

  it.each([
    ['too short', 'Ab1!xyz'],
    ['no lowercase letter', 'CORRECT-HORSE-1'],
    ['no uppercase letter', 'correct-horse-1'],
    ['no number', 'Correct-horse-x'],
    ['no symbol', 'Correcthorse1'],
    ['empty', ''],
  ])('rejects a password that is %s', (_why, password) => {
    expect(newPasswordProblems(password, password).password).toBe(
      "That password doesn't meet the requirements.",
    );
  });

  it.each([
    ['differs', 'Correct-horse-2'],
    ['is empty', ''],
  ])('rejects a confirmation that %s', (_why, confirm) => {
    expect(newPasswordProblems(STRONG, confirm).confirm).toBe("Passwords don't match.");
  });
});
