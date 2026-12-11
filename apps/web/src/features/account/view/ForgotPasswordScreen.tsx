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
import { strings } from '@generated/strings';
import { useAuthSource } from '@shared/auth';

const GENERIC_RESET_TEXT = "Couldn't send the reset email. Please try again.";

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
          <h1>{strings.account.checkEmail.title}</h1>
          <p role="status">{strings.account.resetRequest.sent.body}</p>
        </>
      ) : (
        <ForgotPasswordForm
          pending={state.kind === 'pending'}
          failure={failureTextOf(state)}
          onSubmit={run}
        />
      )}
      <Link to={ACCOUNT_PATH.signIn}>{strings.account.backToSignIn.action}</Link>
    </AuthPage>
  );
}
