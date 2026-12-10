import { useState } from 'react';
import { Link } from 'react-router-dom';
import { authFailureText } from '@features/account/core/authText';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import {
  PASSWORD_REQUIREMENTS_HINT,
  emailProblem,
  newPasswordProblems,
} from '@features/account/core/validation';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import { OAuthButtons } from '@features/account/view/OAuthButtons';
import { failureTextOf, useAction } from '@features/account/view/useAction';
import type { Attempt } from '@features/account/view/useAction';
import { useAuthSource } from '@shared/auth';
import type { Credentials, SignUpReply } from '@shared/auth';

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
      title="Create your account"
      submitLabel="Sign up"
      pendingLabel="Signing up…"
      pending={pending}
      failure={failure}
      onSubmit={submit}
    >
      <FormField
        label="Email"
        type="email"
        autoComplete="email"
        value={email}
        problem={attempted ? emailIssue : null}
        onChange={setEmail}
      />
      <FormField
        label="Password"
        type="password"
        autoComplete="new-password"
        value={password}
        hint={PASSWORD_REQUIREMENTS_HINT}
        problem={attempted ? passwordIssues.password : null}
        onChange={setPassword}
      />
      <FormField
        label="Confirm password"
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
      <h1>Check your email</h1>
      <p role="status">
        We&apos;ve sent you a link to confirm your account. Open it on this device to finish signing
        up.
      </p>
      <Link to={ACCOUNT_PATH.signIn}>Back to sign in</Link>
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
        Have an account? <Link to={ACCOUNT_PATH.signIn}>Sign in</Link>
      </p>
    </AuthPage>
  );
}
