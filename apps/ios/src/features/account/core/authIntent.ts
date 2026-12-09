import type { AuthApiErrorDetail } from '@features/account/core/errors';

export type AuthFailureCause =
  | 'auth_api_rejected'
  | 'no_spendable_credential'
  | 'session_already_active'
  | 'otp_type_not_allowed_for_path'
  | 'verification_named_no_user';

export interface AuthIntentFailure {
  kind: 'failure';
  cause: AuthFailureCause;
  error?: AuthApiErrorDetail;
}

export type AuthIntentResult =
  | { kind: 'success' }
  | AuthIntentFailure
  | { kind: 'deduped' }
  | { kind: 'ignored' };

export const RESET_PASSWORD_ROUTE_SEGMENT = 'reset-password';
