import type { AuthFailureReason } from '@features/account/core/authText';
import { strings } from '@generated/strings';

export type FailureArea = 'signin' | 'signup' | 'recover' | 'link';

export type FailureCause = 'invalid_credentials' | 'network' | 'rate_limited' | 'other';

export function causeOfReason(reason: AuthFailureReason): FailureCause {
  switch (reason) {
    case 'invalid_credentials':
      return 'invalid_credentials';
    case 'network':
      return 'network';
    case 'too_many_attempts':
      return 'rate_limited';
    case 'email_not_confirmed':
    case 'signup_disabled':
    case 'weak_password':
    case 'already_registered':
    case 'unknown':
      return 'other';
  }
}

export function causeOfShownText(text: string): FailureCause {
  switch (text) {
    case strings.account.auth.invalidCredentials.failed:
      return 'invalid_credentials';
    case strings.account.auth.network.failed:
    case strings.account.link.unreachable.failed:
      return 'network';
    case strings.account.auth.tooManyAttempts.failed:
      return 'rate_limited';
    default:
      return 'other';
  }
}
