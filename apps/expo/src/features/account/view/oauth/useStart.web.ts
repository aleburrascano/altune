import { withAuthDeadline, type AppAuth } from '@shared/auth';
import {
  thrownFailure,
  type OAuthFailure,
  type OAuthProvider,
} from '@features/account/core/oauthResult';
import { authRedirectUrl, type AuthLinkHost } from '@features/account/core/authRedirect';
import { useAuthPort, useSignInAuth } from '@features/account/view/signIn/Provider';
import { useAuthLinkHost } from '@features/account/view/auth/useLinkHost';
import type { AuthPort } from '@features/account/ports/ports';

import { useOAuthFlow } from '@features/account/view/oauth/useFlow';

interface WebRedirectDeps {
  auth: AppAuth;
  authPort: AuthPort;
  host: AuthLinkHost;
}

async function redirectToProvider(
  { auth, authPort, host }: WebRedirectDeps,
  provider: OAuthProvider,
): Promise<OAuthFailure | null> {
  const { error } = await withAuthDeadline(
    auth.startOAuth({
      provider,
      options: { redirectTo: authRedirectUrl('callback', host) },
    }),
  );
  return error ? { kind: 'error', reason: authPort.transientReason(error) } : null;
}

async function attemptWebRedirect(
  deps: WebRedirectDeps,
  provider: OAuthProvider,
): Promise<OAuthFailure | null> {
  try {
    return await redirectToProvider(deps, provider);
  } catch (err) {
    return thrownFailure(err);
  }
}

async function beginWebRedirect(
  deps: WebRedirectDeps,
  provider: OAuthProvider,
): Promise<OAuthFailure | null> {
  const failure = await attemptWebRedirect(deps, provider);
  if (failure) deps.authPort.reportSignInFailure(failure.reason);
  return failure;
}

export function useOAuth() {
  const authPort = useAuthPort();
  const auth = useSignInAuth();
  const host = useAuthLinkHost();
  return useOAuthFlow((provider) => beginWebRedirect({ auth, authPort, host }, provider));
}
