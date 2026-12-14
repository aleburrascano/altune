import { ACCOUNT_PATH } from '@features/account/core/paths';
import { newPasswordProblems } from '@features/account/core/validation';
import { useAccountFlows, useWeakPasswordMark } from '@features/account/view/AccountProvider';
import { AuthDone } from '@features/account/view/auth/Done';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import { failureLinesOf, failureTextOf, useAction } from '@features/account/view/useAction';
import { useRecoveryOpen } from '@features/account/view/useRecoveryOpen';
import { strings } from '@generated/strings';
import { ActionLink, useJourneyAction } from '@shared/actions';
import type { Journey } from '@shared/telemetry';
import { beginPasswordSubmitted, useTelemetry } from '@shared/telemetry';
import { useEffect, useState } from 'react';
import { Link, Navigate, useLocation } from 'react-router-dom';

interface ResetRun {
  readonly password: string;
  readonly journey: Journey<'password_submitted'>;
}

interface NewPasswordFormProps {
  pending: boolean;
  failure: string | null;
  failureLines: readonly string[];
  onSubmit: (password: string) => void;
}

function NewPasswordForm({ pending, failure, failureLines, onSubmit }: NewPasswordFormProps) {
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [attempted, setAttempted] = useState(false);
  const problems = newPasswordProblems(password, confirm);

  function submit(): void {
    setAttempted(true);
    if (problems.password === null && problems.confirm === null) onSubmit(password);
  }

  return (
    <AuthForm
      title={strings.account.newPassword.title}
      submitLabel={strings.account.newPassword.action}
      pendingLabel={strings.account.newPassword.pending.status}
      pending={pending}
      failure={failure}
      failureLines={failureLines}
      onSubmit={submit}
    >
      <FormField
        label={strings.account.newPasswordField.title}
        type="password"
        autoComplete="new-password"
        value={password}
        hint={strings.account.passwordRequirements.body}
        problem={attempted ? problems.password : null}
        onChange={setPassword}
      />
      <FormField
        label={strings.account.confirmNewPasswordField.title}
        type="password"
        autoComplete="new-password"
        value={confirm}
        problem={attempted ? problems.confirm : null}
        onChange={setConfirm}
      />
    </AuthForm>
  );
}

function InvalidRecoveryLinkNotice() {
  return (
    <AuthPage>
      <AuthDone tone="warn" icon="errorCircle" title={strings.account.invalidLink.title}>
        <p role="alert" className="muted">
          {strings.account.invalidLink.body}
        </p>
      </AuthDone>
      <ActionLink
        action="password-recovery.expired-link.leave"
        to={ACCOUNT_PATH.forgotPassword}
        className="btn btn-primary"
      >
        {strings.account.invalidLink.action}
      </ActionLink>
    </AuthPage>
  );
}

function PasswordUpdatedNotice() {
  return (
    <AuthPage>
      <AuthDone tone="ok" icon="checkCircle" title={strings.account.passwordUpdated.title}>
        <p role="alert" className="notice warn">
          {strings.account.newPassword.revokeOthers.failed}
        </p>
      </AuthDone>
      <Link to="/" className="btn btn-primary">
        {strings.account.passwordUpdated.action}
      </Link>
    </AuthPage>
  );
}

function ChooseNewPassword() {
  const flows = useAccountFlows();
  const { setWeak } = useWeakPasswordMark();
  const startJourney = useJourneyAction();
  const control = useAction<ResetRun, boolean>(async ({ password, journey }) => {
    const answer = await flows.resetPassword(journey, password);
    if (answer.ok) setWeak(false);
    return answer;
  }, strings.account.newPassword.failed);
  const { state } = control;
  function run(password: string): void {
    if (state.kind === 'pending') return;
    control.run({
      password,
      journey: startJourney('password-recovery.password.submit', beginPasswordSubmitted),
    });
  }
  if (state.kind === 'done') {
    return state.done ? <Navigate to="/" replace /> : <PasswordUpdatedNotice />;
  }
  return (
    <AuthPage>
      <NewPasswordForm
        pending={state.kind === 'pending'}
        failure={failureTextOf(state)}
        failureLines={failureLinesOf(state)}
        onSubmit={run}
      />
    </AuthPage>
  );
}

export function ResetPasswordScreen() {
  const location = useLocation();
  const [openedByWeakSignIn] = useState(useWeakPasswordMark().weak);
  const open = useRecoveryOpen(location.state) || openedByWeakSignIn;
  const telemetry = useTelemetry();
  useEffect(() => {
    telemetry.recordScreenView('reset_password');
  }, [telemetry]);
  return open ? <ChooseNewPassword /> : <InvalidRecoveryLinkNotice />;
}
