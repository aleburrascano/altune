import type { AccountFlows } from '@features/account/ports/accountFlows';
import type { OAuthJourneyStore } from '@features/account/ports/oauthJourneyStore';
import type { AccountDeps } from '@features/account/shell/deps';
import { openLink } from '@features/account/shell/link';
import { attemptSignIn } from '@features/account/shell/login';
import { attemptSignOut, beginSignOut } from '@features/account/shell/logout';
import { attemptOAuthStart } from '@features/account/shell/oauth';
import { appOAuthJourneyStore } from '@features/account/shell/oauthStore';
import { attemptRecover } from '@features/account/shell/recover';
import { attemptSignUp } from '@features/account/shell/register';
import { attemptResetPassword } from '@features/account/shell/resetPassword';

export function createAppAccountFlows(deps: AccountDeps): AccountFlows {
  return createAccountFlows(deps, appOAuthJourneyStore());
}

export function createAccountFlows(deps: AccountDeps, store: OAuthJourneyStore): AccountFlows {
  return {
    signIn: (journey, credentials) => attemptSignIn(deps, journey, credentials),
    signUp: (journey, credentials) => attemptSignUp(deps, journey, credentials),
    recover: (journey, email) => attemptRecover(deps, journey, email),
    resetPassword: (journey, password) => attemptResetPassword(deps, journey, password),
    startOAuth: (journey, area) => attemptOAuthStart(deps, store, journey, area),
    openLink: (run) => openLink(deps, store, run),
    beginSignOut: () => beginSignOut(deps.telemetry),
    signOut: (journeys) => attemptSignOut(deps, journeys),
  };
}
