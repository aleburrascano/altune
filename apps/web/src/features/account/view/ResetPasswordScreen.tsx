import { authFailureText } from '@features/account/core/authText';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { revokeOtherSessions } from '@features/account/core/revokeOthers';
import { newPasswordProblems, PASSWORD_REQUIREMENTS_HINT } from '@features/account/core/validation';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import type { Attempt } from '@features/account/view/useAction';
import { failureTextOf, useAction } from '@features/account/view/useAction';
import { useRecoveryOpen } from '@features/account/view/useRecoveryOpen';
import { strings } from '@generated/strings';
import { useAuthSource } from '@shared/auth';
import { useTelemetry } from '@shared/telemetry';
import { useEffect, useState } from 'react';
import { Link, Navigate, useLocation } from 'react-router-dom';

const GENERIC_UPDATE_TEXT = "Couldn't update your password. Please try again.";
const OTHERS_NOT_REVOKED_TEXT =
  "We couldn't sign out your other devices. They may still be signed in.";

interface NewPasswordFormProps {
  pending: boolean;
  failure: string | null;
  onSubmit: (password: string) => void;
}

function NewPasswordForm({ pending, failure, onSubmit }: NewPasswordFormProps) {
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
      onSubmit={submit}
    >
      <FormField
        label={strings.account.newPasswordField.title}
        type="password"
        autoComplete="new-password"
        value={password}
        hint={PASSWORD_REQUIREMENTS_HINT}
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
      <h1>{strings.account.invalidLink.title}</h1>
      <p role="alert">Open the reset link from your email on this device, or request a new one.</p>
      <Link to={ACCOUNT_PATH.forgotPassword}>{strings.account.invalidLink.action}</Link>
    </AuthPage>
  );
}

function PasswordUpdatedNotice() {
  return (
    <AuthPage>
      <h1>{strings.account.passwordUpdated.title}</h1>
      <p role="alert">{OTHERS_NOT_REVOKED_TEXT}</p>
      <Link to="/">{strings.account.passwordUpdated.action}</Link>
    </AuthPage>
  );
}

function ChooseNewPassword() {
  const source = useAuthSource();
  const { state, run } = useAction<string, boolean>(async (password): Promise<Attempt<boolean>> => {
    const reply = await source.updatePassword(password);
    if (!reply.ok) return { ok: false, text: authFailureText(reply.reason, GENERIC_UPDATE_TEXT) };
    return { ok: true, done: await revokeOtherSessions(source) };
  }, GENERIC_UPDATE_TEXT);
  if (state.kind === 'done') {
    return state.done ? <Navigate to="/" replace /> : <PasswordUpdatedNotice />;
  }
  return (
    <AuthPage>
      <NewPasswordForm
        pending={state.kind === 'pending'}
        failure={failureTextOf(state)}
        onSubmit={run}
      />
    </AuthPage>
  );
}

export function ResetPasswordScreen() {
  const location = useLocation();
  const open = useRecoveryOpen(location.state);
  const telemetry = useTelemetry();
  useEffect(() => {
    telemetry.recordScreenView('reset_password');
  }, [telemetry]);
  return open ? <ChooseNewPassword /> : <InvalidRecoveryLinkNotice />;
}
