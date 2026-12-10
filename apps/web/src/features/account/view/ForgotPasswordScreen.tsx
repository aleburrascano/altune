import { useState } from 'react';
import { Link } from 'react-router-dom';
import { authFailureText } from '@features/account/core/authText';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { emailProblem } from '@features/account/core/validation';
import { AuthForm } from '@features/account/view/auth/Form';
import { AuthPage } from '@features/account/view/auth/Page';
import { FormField } from '@features/account/view/FormField';
import { failureTextOf, useAction } from '@features/account/view/useAction';
import type { Attempt } from '@features/account/view/useAction';
import { useAuthSource } from '@shared/auth';

const GENERIC_RESET_TEXT = "Couldn't send the reset email. Please try again.";
const SENT_TEXT =
  "If an account exists for that email, we've sent a reset link. Check your email and follow it to choose a new password.";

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
      title="Reset your password"
      intro="Enter your email and we'll send you a link to choose a new password."
      submitLabel="Send reset link"
      pendingLabel="Sending…"
      pending={pending}
      failure={failure}
      onSubmit={submit}
    >
      <FormField
        label="Email"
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
  const source = useAuthSource();
  const { state, run } = useAction<string, null>(async (email): Promise<Attempt<null>> => {
    const reply = await source.requestPasswordReset(email);
    return reply.ok
      ? { ok: true, done: null }
      : { ok: false, text: authFailureText(reply.reason, GENERIC_RESET_TEXT) };
  }, GENERIC_RESET_TEXT);
  const sent = state.kind === 'done';
  return (
    <AuthPage>
      {sent ? (
        <>
          <h1>Check your email</h1>
          <p role="status">{SENT_TEXT}</p>
        </>
      ) : (
        <ForgotPasswordForm
          pending={state.kind === 'pending'}
          failure={failureTextOf(state)}
          onSubmit={run}
        />
      )}
      <Link to={ACCOUNT_PATH.signIn}>Back to sign in</Link>
    </AuthPage>
  );
}
