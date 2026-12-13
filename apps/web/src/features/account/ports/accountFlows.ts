import type { Attempt } from '@features/account/core/attempt';
import type { LinkIntent, LinkKind } from '@features/account/core/authLink';
import type { LinkCompleter, LinkOutcome } from '@features/account/core/linkCompleter';
import type { Credentials } from '@shared/auth';
import type { Journey } from '@shared/telemetry';

export type SignUpOutcome = 'signed-in' | 'awaiting-confirmation';

export type OAuthArea = 'signin' | 'signup';

export interface SignOutJourneys {
  readonly screen: Journey<'signout_confirmed'>;
  readonly finish: Journey<'signout_confirmed'>;
}

export interface LinkRun {
  readonly kind: LinkKind;
  readonly intent: LinkIntent;
  readonly completer: LinkCompleter;
  readonly parseMs: number;
}

export interface AccountFlows {
  signIn(journey: Journey<'signin_submitted'>, credentials: Credentials): Promise<Attempt<boolean>>;
  signUp(
    journey: Journey<'signup_submitted'>,
    credentials: Credentials,
  ): Promise<Attempt<SignUpOutcome>>;
  recover(journey: Journey<'recover_submitted'>, email: string): Promise<Attempt<null>>;
  resetPassword(
    journey: Journey<'password_submitted'>,
    password: string,
  ): Promise<Attempt<boolean>>;
  startOAuth(journey: Journey<'oauth_started'>, area: OAuthArea): Promise<Attempt<null>>;
  openLink(run: LinkRun): Promise<LinkOutcome>;
  beginSignOut(): SignOutJourneys;
  signOut(journeys: SignOutJourneys): Promise<boolean>;
}
