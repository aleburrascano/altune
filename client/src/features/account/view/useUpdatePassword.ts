import { warn } from '@shared/log';
import { withAuthDeadline, type AppAuth } from '@shared/auth';
import {
  type SupabaseErrorDetail,
  supabaseErrorDetail,
  type ThrownErrorDetail,
  thrownErrorDetail,
  type UpdatePasswordFailureReason,
} from '@features/account/core/errors';
import { useAuthPort, useSignInAuth } from '@features/account/view/SignInProvider';

import { useAsyncAuthAction } from '@features/account/view/useAsyncAuthAction';

type UpdatePasswordResult =
  | { kind: 'idle' }
  | { kind: 'pending' }
  | { kind: 'ok'; othersRevoked: boolean }
  | { kind: 'error'; reason: UpdatePasswordFailureReason };

const REVOKE_OTHERS_TIMEOUT_MS = 5_000;

function reportRevokeFailure(detail: ThrownErrorDetail | SupabaseErrorDetail): void {
  warn('[auth] revoking the other sessions after a password change failed', detail);
}

async function requestRevoke(auth: AppAuth): Promise<SupabaseErrorDetail | null> {
  const { error } = await withAuthDeadline(auth.signOutOtherSessions(), REVOKE_OTHERS_TIMEOUT_MS);
  return error ? supabaseErrorDetail(error) : null;
}

async function revokeOtherSessionsOnce(auth: AppAuth): Promise<boolean> {
  try {
    const failure = await requestRevoke(auth);
    if (failure) reportRevokeFailure(failure);
    return failure === null;
  } catch (err) {
    reportRevokeFailure(thrownErrorDetail(err));
    return false;
  }
}

async function revokeOtherSessions(auth: AppAuth): Promise<boolean> {
  return (await revokeOtherSessionsOnce(auth)) || (await revokeOtherSessionsOnce(auth));
}

export function useUpdatePassword() {
  const authPort = useAuthPort();
  const auth = useSignInAuth();
  const { state, run } = useAsyncAuthAction<UpdatePasswordResult, [string]>(async (password) => {
    const { error } = await auth.updatePassword({ password });
    if (!error) {
      return { kind: 'ok', othersRevoked: await revokeOtherSessions(auth) };
    }
    warn('[auth] password update failed', supabaseErrorDetail(error));
    return { kind: 'error', reason: authPort.updatePasswordReason(error) };
  });

  return { state, updatePassword: run };
}
