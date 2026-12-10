import { useState } from 'react';
import { Link, Navigate, useLocation } from 'react-router-dom';
import { authFailureText } from '@features/account/core/authText';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { useRecoveryOpen } from '@features/account/view/useRecoveryOpen';
import { PASSWORD_REQUIREMENTS_HINT, newPasswordProblems } from '@features/account/core/validation';
import { revokeOtherSessions } from '@features/account/core/revokeOthers';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import { failureTextOf, useAction } from '@features/account/view/useAction';
import type { Attempt } from '@features/account/view/useAction';
import { useAuthSource } from '@shared/auth';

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
      title="Choose a new password"
      submitLabel="Update password"
      pendingLabel="Updating…"
      pending={pending}
      failure={failure}
      onSubmit={submit}
    >
      <FormField
        label="New password"
        type="password"
        autoComplete="new-password"
        value={password}
        hint={PASSWORD_REQUIREMENTS_HINT}
        problem={attempted ? problems.password : null}
        onChange={setPassword}
      />
      <FormField
        label="Confirm new password"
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
      <h1>This link isn&apos;t valid</h1>
      <p role="alert">Open the reset link from your email on this device, or request a new one.</p>
      <Link to={ACCOUNT_PATH.forgotPassword}>Request a new link</Link>
    </AuthPage>
  );
}

function PasswordUpdatedNotice() {
  return (
    <AuthPage>
      <h1>Password updated</h1>
      <p role="alert">{OTHERS_NOT_REVOKED_TEXT}</p>
      <Link to="/">Continue to Altune</Link>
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
  return open ? <ChooseNewPassword /> : <InvalidRecoveryLinkNotice />;
}
