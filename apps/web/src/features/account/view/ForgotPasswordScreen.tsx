import { ACCOUNT_PATH } from '@features/account/core/paths';
import { emailProblem } from '@features/account/core/validation';
import { useAccountFlows } from '@features/account/view/AccountProvider';
import { AuthDone } from '@features/account/view/auth/Done';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import { failureTextOf, useAction } from '@features/account/view/useAction';
import { strings } from '@generated/strings';
import { ActionLink, useJourneyAction } from '@shared/actions';
import type { Journey } from '@shared/telemetry';
import { beginRecoverSubmitted } from '@shared/telemetry';
import { useState } from 'react';

interface RecoverRun {
  readonly email: string;
  readonly journey: Journey<'recover_submitted'>;
}

interface ForgotPasswordFormProps {
  pending: boolean;
  failure: string | null;
  onSubmit: (email: string) => void;
}

function ForgotPasswordForm({ pending, failure, onSubmit }: ForgotPasswordFormProps) {
  const [email, setEmail] = useState('');
  const [attempted, setAttempted] = useState(false);
  const problem = emailProblem(email);

  function submit(): void {
    setAttempted(true);
    if (problem === null) onSubmit(email.trim());
  }

  return (
    <AuthForm
      title={strings.account.resetRequest.title}
      intro={strings.account.resetRequest.body}
      submitLabel={strings.account.resetRequest.action}
      pendingLabel={strings.account.resetRequest.pending.status}
      pending={pending}
      failure={failure}
      onSubmit={submit}
    >
      <FormField
        label={strings.account.emailField.title}
        type="email"
        autoComplete="email"
        value={email}
        problem={attempted ? problem : null}
        onChange={setEmail}
      />
    </AuthForm>
  );
}

export function ForgotPasswordScreen() {
  const flows = useAccountFlows();
  const startJourney = useJourneyAction();
  const control = useAction<RecoverRun, null>(
    ({ email, journey }) => flows.recover(journey, email),
    strings.account.resetRequest.failed,
  );
  const { state } = control;
  function run(email: string): void {
    if (state.kind === 'pending') return;
    control.run({
      email,
      journey: startJourney('password-recovery.request.submit', beginRecoverSubmitted),
    });
  }
  const sent = state.kind === 'done';
  return (
    <AuthPage>
      {sent ? (
        <AuthDone tone="ok" icon="checkCircle" title={strings.account.checkEmail.title}>
          <p role="status" className="muted">
            {strings.account.resetRequest.sent.body}
          </p>
        </AuthDone>
      ) : (
        <ForgotPasswordForm
          pending={state.kind === 'pending'}
          failure={failureTextOf(state)}
          onSubmit={run}
        />
      )}
      <ActionLink
        action="password-recovery.sign-in.open"
        to={ACCOUNT_PATH.signIn}
        className={sent ? 'btn btn-primary' : 'btn btn-quiet'}
      >
        {strings.account.backToSignIn.action}
      </ActionLink>
    </AuthPage>
  );
}
