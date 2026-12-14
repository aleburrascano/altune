import { ACCOUNT_PATH } from '@features/account/core/paths';
import { emailProblem, newPasswordProblems } from '@features/account/core/validation';
import type { SignUpOutcome } from '@features/account/ports/accountFlows';
import { useAccountFlows } from '@features/account/view/AccountProvider';
import { AuthDone } from '@features/account/view/auth/Done';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import { OAuthButtons } from '@features/account/view/OAuthButtons';
import { failureLinesOf, failureTextOf, useAction } from '@features/account/view/useAction';
import { strings } from '@generated/strings';
import { ActionLink, useJourneyAction } from '@shared/actions';
import type { Credentials } from '@shared/auth';
import type { Journey } from '@shared/telemetry';
import { beginSignupSubmitted } from '@shared/telemetry';
import { useState } from 'react';

interface SignUpRun {
  readonly credentials: Credentials;
  readonly journey: Journey<'signup_submitted'>;
}

interface SignUpFormProps {
  pending: boolean;
  failure: string | null;
  failureLines: readonly string[];
  onSubmit: (credentials: Credentials) => void;
}

function SignUpForm({ pending, failure, failureLines, onSubmit }: SignUpFormProps) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [attempted, setAttempted] = useState(false);
  const emailIssue = emailProblem(email);
  const passwordIssues = newPasswordProblems(password, confirm);

  function submit(): void {
    setAttempted(true);
    if (
      emailIssue !== null ||
      passwordIssues.password !== null ||
      passwordIssues.confirm !== null
    ) {
      return;
    }
    onSubmit({ email: email.trim(), password });
  }

  return (
    <AuthForm
      title={strings.account.signUp.title}
      submitLabel={strings.account.signUp.action}
      pendingLabel={strings.account.signUp.pending.status}
      pending={pending}
      failure={failure}
      failureLines={failureLines}
      onSubmit={submit}
    >
      <FormField
        label={strings.account.emailField.title}
        type="email"
        autoComplete="email"
        value={email}
        problem={attempted ? emailIssue : null}
        onChange={setEmail}
      />
      <FormField
        label={strings.account.passwordField.title}
        type="password"
        autoComplete="new-password"
        value={password}
        hint={strings.account.passwordRequirements.body}
        problem={attempted ? passwordIssues.password : null}
        onChange={setPassword}
      />
      <FormField
        label={strings.account.confirmPasswordField.title}
        type="password"
        autoComplete="new-password"
        value={confirm}
        problem={attempted ? passwordIssues.confirm : null}
        onChange={setConfirm}
      />
    </AuthForm>
  );
}

function CheckEmailNotice() {
  return (
    <AuthPage>
      <AuthDone tone="ok" icon="checkCircle" title={strings.account.checkEmail.title}>
        <p role="status" className="muted">
          {strings.account.signUp.sent.body}
        </p>
      </AuthDone>
      <ActionLink
        action="sign-up.notice.leave"
        to={ACCOUNT_PATH.signIn}
        className="btn btn-primary"
      >
        {strings.account.backToSignIn.action}
      </ActionLink>
    </AuthPage>
  );
}

export function SignUpScreen() {
  const flows = useAccountFlows();
  const startJourney = useJourneyAction();
  const control = useAction<SignUpRun, SignUpOutcome>(
    ({ credentials, journey }) => flows.signUp(journey, credentials),
    strings.account.signUp.failed,
  );
  const { state } = control;
  function run(credentials: Credentials): void {
    if (state.kind === 'pending') return;
    control.run({
      credentials,
      journey: startJourney('sign-up.form.submit', beginSignupSubmitted),
    });
  }
  if (state.kind === 'done' && state.done === 'awaiting-confirmation') return <CheckEmailNotice />;
  return (
    <AuthPage>
      <SignUpForm
        pending={state.kind === 'pending'}
        failure={failureTextOf(state)}
        failureLines={failureLinesOf(state)}
        onSubmit={run}
      />
      <OAuthButtons action="sign-up.google.start" />
      <p className="auth-switch">
        {strings.account.signUp.prompt.body}{' '}
        <ActionLink action="sign-up.sign-in.open" to={ACCOUNT_PATH.signIn}>
          {strings.account.signIn.action}
        </ActionLink>
      </p>
    </AuthPage>
  );
}
