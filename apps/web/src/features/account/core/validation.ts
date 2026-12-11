import { strings } from '@generated/strings';

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const MIN_PASSWORD_LENGTH = 8;
const LOWERCASE_LETTER_PATTERN = /[a-z]/;
const UPPERCASE_LETTER_PATTERN = /[A-Z]/;
const DIGIT_PATTERN = /[0-9]/;
const SYMBOL_PATTERN = /[^A-Za-z0-9]/;

export function emailProblem(email: string): string | null {
  return EMAIL_PATTERN.test(email.trim()) ? null : strings.account.emailField.invalid.failed;
}

function meetsPasswordRules(password: string): boolean {
  return (
    password.length >= MIN_PASSWORD_LENGTH &&
    LOWERCASE_LETTER_PATTERN.test(password) &&
    UPPERCASE_LETTER_PATTERN.test(password) &&
    DIGIT_PATTERN.test(password) &&
    SYMBOL_PATTERN.test(password)
  );
}

export interface NewPasswordProblems {
  readonly password: string | null;
  readonly confirm: string | null;
}

export function newPasswordProblems(password: string, confirm: string): NewPasswordProblems {
  return {
    password: meetsPasswordRules(password) ? null : strings.account.newPasswordField.weak.failed,
    confirm:
      confirm !== '' && password === confirm
        ? null
        : strings.account.confirmPasswordField.mismatch.failed,
  };
}
