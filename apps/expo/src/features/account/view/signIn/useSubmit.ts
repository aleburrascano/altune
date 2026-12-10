import type { SignInFailureReason } from '@features/account/core/errors';
import {
  useAttemptLockout,
  useAuthPort,
  useSignInHealth,
  useSignInAuth,
} from '@features/account/view/signIn/Provider';

import { useAsyncAuthAction } from '@features/account/view/useAsyncAuthAction';

type SignInResult =
  | { kind: 'idle' }
  | { kind: 'pending' }
  | { kind: 'ok' }
  | { kind: 'error'; reason: SignInFailureReason };

export function useSignIn() {
  const authPort = useAuthPort();
  const auth = useSignInAuth();
  const lockout = useAttemptLockout();
  const health = useSignInHealth();
  const { state, run } = useAsyncAuthAction<SignInResult, [string, string]>(
    lockout.guard(
      'sign-in',
      async (email: string, password: string) => {
        const { error } = await auth.signInWithPassword({ email, password });
        if (!error) {
          health.recordSignInOk();
          return { kind: 'ok' } as const;
        }
        const reason = authPort.signInReason(error);
        authPort.reportSignInFailure(reason);
        return { kind: 'error', reason } as const;
      },
      (outcome) => outcome.kind === 'error' && outcome.reason === 'invalid_credentials',
    ),
  );

  return { state, signIn: run };
}
