import { PASSWORD_REQUIREMENTS_HINT } from '@features/account/core/validation';
import type {
  SignInFailureReason,
  SignUpFailureReason,
  UpdatePasswordFailureReason,
} from '@shared/auth';

export type AuthFailureReason =
  | SignInFailureReason
  | SignUpFailureReason
  | UpdatePasswordFailureReason;

export function authFailureText(reason: AuthFailureReason, generic: string): string {
  switch (reason) {
    case 'network':
      return "Can't reach the server. Check your connection and try again.";
    case 'too_many_attempts':
      return 'Too many attempts. Wait a moment and try again.';
    case 'invalid_credentials':
      return 'Email or password is incorrect.';
    case 'email_not_confirmed':
      return 'Confirm your email first. Check your inbox for the confirmation link.';
    case 'signup_disabled':
      return 'Sign-ups are closed right now.';
    case 'weak_password':
      return `Choose a stronger password. ${PASSWORD_REQUIREMENTS_HINT}`;
    case 'already_registered':
    case 'unknown':
      return generic;
  }
}
