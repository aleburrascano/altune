import { NetworkError } from '@shared/failure';
import { withAuthDeadline, type AppAuth } from '@shared/auth';
import { useNavigator } from '@shared/navigation';
import { authRedirectUrl, type AuthLinkHost } from '@features/account/core/authRedirect';
import type { AuthBrowser, AuthIntents, AuthPort, AuthRouter } from '@features/account/ports/ports';
import {
  OAUTH_BROWSER_TIMEOUT_MS,
  thrownFailure,
  type OAuthFailure,
  type OAuthOutcome,
  type OAuthProvider,
} from '@features/account/core/oauthResult';
import { parseAuthLink } from '@features/account/core/parseAuthLink';
import {
  useAuthBrowser,
  useAuthIntents,
  useAuthPort,
  useSignInAuth,
} from '@features/account/view/signIn/Provider';
import { useAuthLinkHost } from '@features/account/view/auth/useLinkHost';

import { useOAuthFlow } from '@features/account/view/oauth/useFlow';
import { isPresent } from '@features/account/core/isPresent';

interface OAuthDeps {
  auth: AppAuth;
  authPort: AuthPort;
  browser: AuthBrowser;
  intents: AuthIntents;
  router: AuthRouter;
  host: AuthLinkHost;
}

type AuthorizationRequest = { kind: 'authorization_url'; url: string } | OAuthFailure;

async function requestAuthorizationUrl(
  { auth, authPort, host }: OAuthDeps,
  provider: OAuthProvider,
): Promise<AuthorizationRequest> {
  const { data: authorization, error } = await withAuthDeadline(
    auth.startOAuth({
      provider,
      options: { redirectTo: authRedirectUrl('callback', host), skipBrowserRedirect: true },
    }),
  );
  if (error) return { kind: 'error', reason: authPort.transientReason(error) };
  if (!isPresent(authorization.url)) return { kind: 'error', reason: 'unknown' };
  return { kind: 'authorization_url', url: authorization.url };
}

async function redirectFromBrowser(
  { browser, host }: OAuthDeps,
  authorizationUrl: string,
): Promise<string | null> {
  let session: Awaited<ReturnType<AuthBrowser['openAuthSession']>>;
  try {
    session = await withAuthDeadline(
      browser.openAuthSession(authorizationUrl, authRedirectUrl('callback', host)),
      OAUTH_BROWSER_TIMEOUT_MS,
    );
  } catch (err) {
    if (err instanceof NetworkError && err.failure === 'timeout') {
      browser.dismissAuthSession();
      return null;
    }
    throw err;
  }
  return session.type === 'success' && isPresent(session.url) ? session.url : null;
}

async function exchangeRedirect(
  { authPort, intents, router, host }: OAuthDeps,
  redirectUrl: string,
): Promise<OAuthOutcome> {
  const outcome = await withAuthDeadline(
    intents.complete(parseAuthLink(redirectUrl, host), router),
  );
  const exchanged = outcome.kind === 'success' || outcome.kind === 'deduped';
  if (exchanged) return { kind: 'ok' };
  const reason =
    outcome.kind === 'failure' && outcome.error
      ? authPort.transientReason(outcome.error)
      : 'unknown';
  return { kind: 'error', reason };
}

async function authorizeAndExchange(
  deps: OAuthDeps,
  provider: OAuthProvider,
): Promise<OAuthOutcome> {
  const authorization = await requestAuthorizationUrl(deps, provider);
  if (authorization.kind !== 'authorization_url') return authorization;
  const redirectUrl = await redirectFromBrowser(deps, authorization.url);
  if (!isPresent(redirectUrl)) return { kind: 'cancelled' };
  return exchangeRedirect(deps, redirectUrl);
}

async function attemptSignIn(deps: OAuthDeps, provider: OAuthProvider): Promise<OAuthOutcome> {
  try {
    return await authorizeAndExchange(deps, provider);
  } catch (err) {
    return thrownFailure(err);
  }
}

async function signInOutcome(deps: OAuthDeps, provider: OAuthProvider): Promise<OAuthOutcome> {
  const outcome = await attemptSignIn(deps, provider);
  if (outcome.kind === 'error') deps.authPort.reportSignInFailure(outcome.reason);
  return outcome;
}

export function useOAuth() {
  const router = useNavigator();
  const authPort = useAuthPort();
  const browser = useAuthBrowser();
  const intents = useAuthIntents();
  const auth = useSignInAuth();
  const host = useAuthLinkHost();
  return useOAuthFlow((provider) =>
    signInOutcome({ auth, authPort, browser, intents, router, host }, provider),
  );
}
