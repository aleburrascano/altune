export const PASSWORD_REQUIREMENTS_HINT =
  'Use 8+ characters with upper- and lowercase letters, a number, and a symbol.';

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function isValidEmail(email: string): boolean {
  return EMAIL_RE.test(email.trim());
}

type PasswordIssue = 'too_short' | 'no_lowercase' | 'no_uppercase' | 'no_number' | 'no_symbol';

const MIN_PASSWORD_LENGTH = 8;
const LOWERCASE_LETTER_PATTERN = /[a-z]/;
const UPPERCASE_LETTER_PATTERN = /[A-Z]/;
const DIGIT_PATTERN = /[0-9]/;
const SYMBOL_PATTERN = /[^A-Za-z0-9]/;

const PASSWORD_RULES: readonly (readonly [PasswordIssue, (password: string) => boolean])[] = [
  ['too_short', (p) => p.length < MIN_PASSWORD_LENGTH],
  ['no_lowercase', (p) => !LOWERCASE_LETTER_PATTERN.test(p)],
  ['no_uppercase', (p) => !UPPERCASE_LETTER_PATTERN.test(p)],
  ['no_number', (p) => !DIGIT_PATTERN.test(p)],
  ['no_symbol', (p) => !SYMBOL_PATTERN.test(p)],
];

function validatePassword(password: string): PasswordIssue[] {
  const issues: PasswordIssue[] = [];
  for (const [issue, failed] of PASSWORD_RULES) {
    if (failed(password)) issues.push(issue);
  }
  return issues;
}

function passwordsMatch(password: string, confirm: string): boolean {
  return confirm.length > 0 && password === confirm;
}

interface NewPasswordFormState {
  showPasswordError: boolean;
  showConfirmError: boolean;
  valid: boolean;
}

export function newPasswordFormState(password: string, confirm: string): NewPasswordFormState {
  const issues = validatePassword(password);
  const matches = passwordsMatch(password, confirm);
  return {
    showPasswordError: issues.length > 0 && password.length > 0,
    showConfirmError: confirm.length > 0 && !matches,
    valid: issues.length === 0 && matches,
  };
}
