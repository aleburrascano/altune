import { warn } from '@shared/log';
import { type AppAuth } from '@shared/auth';

import {
  useAttemptLockout,
  useAuthPort,
  useSignInAuth,
} from '@features/signIn/view/SignInProvider';
import {
  type SupabaseAuthErrorLike,
  supabaseErrorDetail,
  type TransientAuthReason,
} from '@features/signIn/core/errors';
import type { AuthPort } from '@features/signIn/ports/ports';
import { authRedirectUrl, type AuthLinkHost } from '@features/signIn/core/authRedirect';
import { useAuthLinkHost } from '@features/signIn/view/useAuthLinkHost';

import { useAsyncAuthAction } from '@features/signIn/view/useAsyncAuthAction';

type ResetRequestResult =
  | { kind: 'idle' }
  | { kind: 'pending' }
  | { kind: 'sent' }
  | {
      kind: 'error';
      reason: TransientAuthReason;
    };

async function requestReset(auth: AppAuth, authPort: AuthPort, host: AuthLinkHost, email: string) {
  const { error } = await auth.requestPasswordReset(email.trim(), {
    redirectTo: authRedirectUrl('recovery', host),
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
  const auth = useSignInAuth();
  const lockout = useAttemptLockout();
  const host = useAuthLinkHost();
  const { state, run } = useAsyncAuthAction<ResetRequestResult, [string]>(
    lockout.guard(
      'reset-request',
      (email: string) => requestReset(auth, authPort, host, email),
      (outcome) => outcome.kind === 'error' && outcome.reason === 'unknown',
    ),
  );

  return { state, requestReset: run };
}
