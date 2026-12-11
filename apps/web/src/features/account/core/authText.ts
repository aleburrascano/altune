import { strings } from '@generated/strings';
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
      return strings.account.auth.network.failed;
    case 'too_many_attempts':
      return strings.account.auth.tooManyAttempts.failed;
    case 'invalid_credentials':
      return strings.account.auth.invalidCredentials.failed;
    case 'email_not_confirmed':
      return strings.account.auth.emailNotConfirmed.failed;
    case 'signup_disabled':
      return strings.account.auth.signUpClosed.failed;
    case 'weak_password':
      return strings.account.auth.weakPassword.failed({
        requirements: strings.account.passwordRequirements.body,
      });
    case 'already_registered':
    case 'unknown':
      return generic;
  }
}
