import { signInFailureText } from '@features/account/core/signIn';
import { useAccountFlows } from '@features/account/view/AccountProvider';
import { useAction } from '@features/account/view/useAction';
import { useJourneyAction } from '@shared/actions';
import type { Credentials } from '@shared/auth';
import type { Journey } from '@shared/telemetry';
import { beginSigninSubmitted } from '@shared/telemetry';

interface SignInRun {
  readonly credentials: Credentials;
  readonly journey: Journey<'signin_submitted'>;
}

export function useSignIn() {
  const flows = useAccountFlows();
  const startJourney = useJourneyAction();
  const control = useAction<SignInRun, null>(
    ({ credentials, journey }) => flows.signIn(journey, credentials),
    signInFailureText('unknown'),
  );
  return {
    state: control.state,
    run: (credentials: Credentials): void => {
      if (control.state.kind === 'pending') return;
      control.run({
        credentials,
        journey: startJourney('sign-in.form.submit', beginSigninSubmitted),
      });
    },
  };
}
