import { useAccountFlows } from '@features/account/view/AccountProvider';
import { useAction } from '@features/account/view/useAction';
import { strings } from '@generated/strings';
import { ActionButton, useJourneyAction, usePerformAction } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { Journey } from '@shared/telemetry';
import { beginOauthStarted, useTelemetry } from '@shared/telemetry';
import { useEffect } from 'react';

const SPINNER_PX = 16;

type GoogleAction = 'sign-in.google.start' | 'sign-up.google.start';

interface OAuthButtonsProps {
  action: GoogleAction;
}

export function OAuthButtons({ action }: OAuthButtonsProps) {
  const flows = useAccountFlows();
  const telemetry = useTelemetry();
  const startJourney = useJourneyAction();
  const perform = usePerformAction();
  const area = action === 'sign-in.google.start' ? 'signin' : 'signup';
  const { state, run, reset } = useAction<Journey<'oauth_started'>, null>(
    (journey) => flows.startOAuth(journey, area),
    strings.account.oauth.failed,
  );
  const pending = state.kind === 'pending';

  useEffect(() => {
    function restoredFromCache(event: PageTransitionEvent): void {
      if (event.persisted) reset();
    }
    window.addEventListener('pageshow', restoredFromCache);
    return () => {
      window.removeEventListener('pageshow', restoredFromCache);
    };
  }, [reset]);

  function start(): void {
    if (pending) return;
    if (action === 'sign-in.google.start') {
      run(startJourney(action, beginOauthStarted));
      return;
    }
    perform(action);
    const started = beginOauthStarted(telemetry.journeyEnv);
    telemetry.record(started.event);
    run(started.journey);
  }

  return (
    <section aria-label={strings.account.otherWays.label} className="stack auth-other">
      <p className="auth-or">
        <span>{strings.account.divider.body}</span>
      </p>
      <ActionButton action={action} className="btn" disabled={pending} onGuardedAct={start}>
        {pending && (
          <span className="spin">
            <Icon name="retry" size={SPINNER_PX} />
          </span>
        )}
        {pending ? strings.account.google.pending.status : strings.account.google.action}
      </ActionButton>
      {state.kind === 'failed' && (
        <p role="alert" className="problem field-problem">
          <Icon name="errorCircle" size={SPINNER_PX} />
          <span>{state.text}</span>
        </p>
      )}
    </section>
  );
}
