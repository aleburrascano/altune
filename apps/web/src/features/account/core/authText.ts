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

function weakReasonText(code: string): string {
  switch (code) {
    case 'length':
      return strings.account.weakPassword.length.body;
    case 'characters':
      return strings.account.weakPassword.characters.body;
    default:
      return strings.account.weakPassword.unknown.body({ code });
  }
}

function weakPasswordText(weakReasons: readonly string[]): string {
  if (weakReasons.length === 0) {
    return strings.account.auth.weakPassword.failed({
      requirements: strings.account.passwordRequirements.body,
    });
  }
  return strings.account.weakPassword.title;
}

const NO_LINES: readonly string[] = [];

export function authFailureLines(
  reason: AuthFailureReason,
  weakReasons: readonly string[] | undefined,
): readonly string[] {
  return reason === 'weak_password' && weakReasons !== undefined
    ? weakReasons.map(weakReasonText)
    : NO_LINES;
}

export function authFailureText(
  reason: AuthFailureReason,
  generic: string,
  weakReasons: readonly string[] = [],
): string {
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
      return weakPasswordText(weakReasons);
    case 'already_registered':
    case 'unknown':
      return generic;
  }
}
