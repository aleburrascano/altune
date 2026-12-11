import { authFailureText } from '@features/account/core/authText';
import { emailProblem } from '@features/account/core/validation';
import type { SignInFailureReason } from '@shared/auth';

const PASSWORD_PROBLEM = 'Enter your password.';
const GENERIC_SIGN_IN_TEXT = "Couldn't sign you in. Please try again.";

export interface SignInProblems {
  readonly email: string | null;
  readonly password: string | null;
}

export const NO_PROBLEMS: SignInProblems = { email: null, password: null };

export function signInProblems(email: string, password: string): SignInProblems {
  return {
    email: emailProblem(email),
    password: password === '' ? PASSWORD_PROBLEM : null,
  };
}

export function hasProblems(problems: SignInProblems): boolean {
  return problems.email !== null || problems.password !== null;
}

export function signInFailureText(reason: SignInFailureReason): string {
  return authFailureText(reason, GENERIC_SIGN_IN_TEXT);
}
