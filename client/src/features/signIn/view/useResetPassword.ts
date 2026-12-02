import { warn } from '@shared/log';
import { requestPasswordReset } from '@shared/auth';

import { useAttemptLockout, useAuthPort } from '@features/signIn/view/SignInProvider';
import {
  type SupabaseAuthErrorLike,
  supabaseErrorDetail,
  type TransientAuthReason,
} from '@features/signIn/core/errors';
import type { AuthPort } from '@features/signIn/ports/ports';
import { authRedirectUrl } from '@features/signIn/core/authRedirect';

import { useAsyncAuthAction } from '@features/signIn/view/useAsyncAuthAction';

type ResetRequestResult =
  | { kind: 'idle' }
  | { kind: 'pending' }
  | { kind: 'sent' }
  | {
      kind: 'error';
      reason: TransientAuthReason;
    };

async function requestReset(authPort: AuthPort, email: string) {
  const { error } = await requestPasswordReset(email.trim(), {
    redirectTo: authRedirectUrl('recovery'),
  });
  if (error) return failure(authPort, error);
  return { kind: 'sent' } as const;
}

function failure(authPort: AuthPort, error: SupabaseAuthErrorLike) {
  warn('[auth] password reset request failed', supabaseErrorDetail(error));
  return { kind: 'error', reason: authPort.transientReason(error) } as const;
}

export function useResetPassword() {
  const authPort = useAuthPort();
  const lockout = useAttemptLockout();
  const { state, run } = useAsyncAuthAction<ResetRequestResult, [string]>(
    lockout.guard(
      'reset-request',
      (email: string) => requestReset(authPort, email),
      (outcome) => outcome.kind === 'error' && outcome.reason === 'unknown',
    ),
  );

  return { state, requestReset: run };
}
