import { withAuthDeadline, type AppAuth } from '@shared/auth';
import {
  thrownFailure,
  type OAuthFailure,
  type OAuthProvider,
} from '@features/signIn/core/oauthResult';
import { authRedirectUrl } from '@features/signIn/core/authRedirect';
import { useAuthPort, useSignInAuth } from '@features/signIn/view/SignInProvider';
import type { AuthPort } from '@features/signIn/ports/ports';

import { useOAuthFlow } from '@features/signIn/view/useOAuthFlow';

async function redirectToProvider(
  auth: AppAuth,
  authPort: AuthPort,
  provider: OAuthProvider,
): Promise<OAuthFailure | null> {
  const { error } = await withAuthDeadline(
    auth.startOAuth({
      provider,
      options: { redirectTo: authRedirectUrl('callback') },
    }),
  );
  return error ? { kind: 'error', reason: authPort.transientReason(error) } : null;
}

async function attemptWebRedirect(
  auth: AppAuth,
  authPort: AuthPort,
  provider: OAuthProvider,
): Promise<OAuthFailure | null> {
  try {
    return await redirectToProvider(auth, authPort, provider);
  } catch (err) {
    return thrownFailure(err);
  }
}

async function beginWebRedirect(
  auth: AppAuth,
  authPort: AuthPort,
  provider: OAuthProvider,
): Promise<OAuthFailure | null> {
  const failure = await attemptWebRedirect(auth, authPort, provider);
  if (failure) authPort.reportSignInFailure(failure.reason);
  return failure;
}

export function useOAuth() {
  const authPort = useAuthPort();
  const auth = useSignInAuth();
  return useOAuthFlow((provider) => beginWebRedirect(auth, authPort, provider));
}
