import type { SignInFailureReason } from '@shared/auth';

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

const EMAIL_PROBLEM = 'Enter a valid email address.';
const PASSWORD_PROBLEM = 'Enter your password.';

const FAILURE_TEXT: Readonly<Record<SignInFailureReason, string>> = {
  invalid_credentials: 'Email or password is incorrect.',
  email_not_confirmed: 'Confirm your email first. Check your inbox for the confirmation link.',
  network: "Can't reach the server. Check your connection and try again.",
  too_many_attempts: 'Too many attempts. Wait a moment and try again.',
  unknown: "Couldn't sign you in. Please try again.",
};

export interface SignInProblems {
  readonly email: string | null;
  readonly password: string | null;
}

export const NO_PROBLEMS: SignInProblems = { email: null, password: null };

function isValidEmail(email: string): boolean {
  return EMAIL_PATTERN.test(email.trim());
}

export function signInProblems(email: string, password: string): SignInProblems {
  return {
    email: isValidEmail(email) ? null : EMAIL_PROBLEM,
    password: password === '' ? PASSWORD_PROBLEM : null,
  };
}

export function hasProblems(problems: SignInProblems): boolean {
  return problems.email !== null || problems.password !== null;
}

export function signInFailureText(reason: SignInFailureReason): string {
  return FAILURE_TEXT[reason];
}
