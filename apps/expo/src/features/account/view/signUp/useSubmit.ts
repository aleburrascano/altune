import { warn } from '@shared/log';
import { type AppAuth } from '@shared/auth';

import { authApiErrorDetail, type SignUpFailureReason } from '@features/account/core/errors';
import { authRedirectUrl } from '@features/account/core/authRedirect';
import { useAuthLinkHost } from '@features/account/view/auth/useLinkHost';
import { useAuthPort, useSignInAuth } from '@features/account/view/signIn/Provider';

import { useAsyncAuthAction } from '@features/account/view/useAsyncAuthAction';

type SignUpResult =
  | { kind: 'idle' }
  | { kind: 'pending' }
  | { kind: 'ok' }
  | { kind: 'awaiting-confirmation' }
  | { kind: 'error'; reason: SignUpFailureReason };

type SettledSignUp = Exclude<SignUpResult, { kind: 'idle' | 'pending' }>;

type SignUpResponseData = Awaited<ReturnType<AppAuth['signUp']>>['data'];

function signUpOutcome(response: SignUpResponseData): SettledSignUp {
  if (response.session) return { kind: 'ok' };
  const identities = response.user?.identities;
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
  const auth = useSignInAuth();
  const host = useAuthLinkHost();
  const { state, run } = useAsyncAuthAction<SignUpResult, [string, string]>(
    async (email, password) => {
      const { data: response, error } = await auth.signUp({
        email,
        password,
        options: { emailRedirectTo: authRedirectUrl('confirm', host) },
      });
      if (error) {
        warn('[auth] sign-up failed', authApiErrorDetail(error));
        return { kind: 'error', reason: authPort.signUpReason(error) };
      }
      return signUpOutcome(response);
    },
  );

  return { state, signUp: run };
}
