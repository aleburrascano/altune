import { warn } from '@shared/log';
import { signUp } from '@shared/auth';

import { supabaseErrorDetail, type SignUpFailureReason } from '@features/signIn/core/errors';
import { authRedirectUrl } from '@features/signIn/core/authRedirect';
import { useAuthPort } from '@features/signIn/view/SignInProvider';

import { useAsyncAuthAction } from '@features/signIn/view/useAsyncAuthAction';

type SignUpResult =
  | { kind: 'idle' }
  | { kind: 'pending' }
  | { kind: 'ok' }
  | { kind: 'awaiting-confirmation' }
  | { kind: 'error'; reason: SignUpFailureReason };

type SettledSignUp = Exclude<SignUpResult, { kind: 'idle' | 'pending' }>;

type SignUpResponseData = Awaited<ReturnType<typeof signUp>>['data'];

function signUpOutcome(data: SignUpResponseData): SettledSignUp {
  if (data.session) return { kind: 'ok' };
  const identities = data.user?.identities;
  if (!Array.isArray(identities)) {
    warn('[auth] sign-up response carried no identities list', {
      identitiesType: typeof identities,
    });
    return { kind: 'error', reason: 'unknown' };
  }
  return identities.length === 0
    ? { kind: 'error', reason: 'already_registered' }
    : { kind: 'awaiting-confirmation' };
}

export function useSignUp() {
  const authPort = useAuthPort();
  const { state, run } = useAsyncAuthAction<SignUpResult, [string, string]>(
    async (email, password) => {
      const { data: response, error } = await signUp({
        email,
        password,
        options: { emailRedirectTo: authRedirectUrl('confirm') },
      });
      if (error) {
        warn('[auth] sign-up failed', supabaseErrorDetail(error));
        return { kind: 'error', reason: authPort.signUpReason(error) };
      }
      return signUpOutcome(response);
    },
  );

  return { state, signUp: run };
}
