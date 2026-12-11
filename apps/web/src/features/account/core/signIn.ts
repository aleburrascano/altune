import { authFailureText } from '@features/account/core/authText';
import { emailProblem } from '@features/account/core/validation';
import { strings } from '@generated/strings';
import type { SignInFailureReason } from '@shared/auth';

export interface SignInProblems {
  readonly email: string | null;
  readonly password: string | null;
}

export const NO_PROBLEMS: SignInProblems = { email: null, password: null };

export function signInProblems(email: string, password: string): SignInProblems {
  return {
    email: emailProblem(email),
    password: password === '' ? strings.account.passwordField.missing.failed : null,
  };
}

export function hasProblems(problems: SignInProblems): boolean {
  return problems.email !== null || problems.password !== null;
}

export function signInFailureText(reason: SignInFailureReason): string {
  return authFailureText(reason, strings.account.signIn.failed);
}
