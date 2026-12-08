export const PASSWORD_REQUIREMENTS_HINT =
  'Use 8+ characters with upper- and lowercase letters, a number, and a symbol.';

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const MIN_PASSWORD_LENGTH = 8;
const LOWERCASE_LETTER_PATTERN = /[a-z]/;
const UPPERCASE_LETTER_PATTERN = /[A-Z]/;
const DIGIT_PATTERN = /[0-9]/;
const SYMBOL_PATTERN = /[^A-Za-z0-9]/;

const EMAIL_PROBLEM = 'Enter a valid email address.';
const PASSWORD_PROBLEM = "That password doesn't meet the requirements.";
const CONFIRM_PROBLEM = "Passwords don't match.";

export function emailProblem(email: string): string | null {
  return EMAIL_PATTERN.test(email.trim()) ? null : EMAIL_PROBLEM;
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
    password: meetsPasswordRules(password) ? null : PASSWORD_PROBLEM,
    confirm: confirm !== '' && password === confirm ? null : CONFIRM_PROBLEM,
  };
}
