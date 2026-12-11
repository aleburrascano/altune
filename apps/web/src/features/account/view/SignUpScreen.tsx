import { authFailureText } from '@features/account/core/authText';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import {
  emailProblem,
  newPasswordProblems,
  PASSWORD_REQUIREMENTS_HINT,
} from '@features/account/core/validation';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import { OAuthButtons } from '@features/account/view/OAuthButtons';
import type { Attempt } from '@features/account/view/useAction';
import { failureTextOf, useAction } from '@features/account/view/useAction';
import { strings } from '@generated/strings';
import type { Credentials, SignUpReply } from '@shared/auth';
import { useAuthSource } from '@shared/auth';
import { useState } from 'react';
import { Link } from 'react-router-dom';

type SignUpOutcome = Extract<SignUpReply, { ok: true }>['outcome'];

const GENERIC_SIGN_UP_TEXT = "Couldn't create your account. Please try again.";

interface SignUpFormProps {
  pending: boolean;
  failure: string | null;
  onSubmit: (credentials: Credentials) => void;
}

function SignUpForm({ pending, failure, onSubmit }: SignUpFormProps) {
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
        hint={PASSWORD_REQUIREMENTS_HINT}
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
      <h1>{strings.account.checkEmail.title}</h1>
      <p role="status">{strings.account.signUp.sent.body}</p>
      <Link to={ACCOUNT_PATH.signIn}>{strings.account.backToSignIn.action}</Link>
    </AuthPage>
  );
}

export function SignUpScreen() {
  const source = useAuthSource();
  const { state, run } = useAction<Credentials, SignUpOutcome>(
    async (credentials): Promise<Attempt<SignUpOutcome>> => {
      const reply = await source.signUp(credentials);
      return reply.ok
        ? { ok: true, done: reply.outcome }
        : { ok: false, text: authFailureText(reply.reason, GENERIC_SIGN_UP_TEXT) };
    },
    GENERIC_SIGN_UP_TEXT,
  );
  if (state.kind === 'done' && state.done === 'awaiting-confirmation') return <CheckEmailNotice />;
  return (
    <AuthPage>
      <SignUpForm
        pending={state.kind === 'pending'}
        failure={failureTextOf(state)}
        onSubmit={run}
      />
      <OAuthButtons />
      <p>
        {strings.account.signUp.prompt.body}{' '}
        <Link to={ACCOUNT_PATH.signIn}>{strings.account.signIn.action}</Link>
      </p>
    </AuthPage>
  );
}
