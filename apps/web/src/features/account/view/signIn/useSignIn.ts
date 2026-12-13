import { signInFailureText } from '@features/account/core/signIn';
import { useAccountFlows, useWeakPasswordMark } from '@features/account/view/AccountProvider';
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
  const { setWeak } = useWeakPasswordMark();
  const startJourney = useJourneyAction();
  const control = useAction<SignInRun, boolean>(async ({ credentials, journey }) => {
    const answer = await flows.signIn(journey, credentials);
    setWeak(answer.ok && answer.done);
    return answer;
  }, signInFailureText('unknown'));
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
