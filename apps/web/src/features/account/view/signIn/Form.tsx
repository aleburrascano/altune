import { ACCOUNT_PATH } from '@features/account/core/paths';
import { hasProblems, NO_PROBLEMS, signInProblems } from '@features/account/core/signIn';
import { AuthForm } from '@features/account/view/auth/Form';
import { FormField } from '@features/account/view/FormField';
import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';
import type { Credentials } from '@shared/auth';
import { useState } from 'react';

interface SignInFormProps {
  pending: boolean;
  failure: string | null;
  onSubmit: (credentials: Credentials) => void;
}

export function SignInForm({ pending, failure, onSubmit }: SignInFormProps) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [attempted, setAttempted] = useState(false);
  const problems = attempted ? signInProblems(email, password) : NO_PROBLEMS;

  function submit(): void {
    setAttempted(true);
    if (hasProblems(signInProblems(email, password))) return;
    onSubmit({ email: email.trim(), password });
  }

  return (
    <AuthForm
      title={strings.account.signIn.title}
      submitLabel={strings.account.signIn.action}
      pendingLabel={strings.account.signIn.pending.status}
      pending={pending}
      failure={failure}
      onSubmit={submit}
    >
      <FormField
        label={strings.account.emailField.title}
        type="email"
        autoComplete="email"
        value={email}
        problem={problems.email}
        onChange={setEmail}
      />
      <FormField
        label={strings.account.passwordField.title}
        type="password"
        autoComplete="current-password"
        value={password}
        problem={problems.password}
        onChange={setPassword}
      />
      <div className="auth-forgot">
        <ActionLink action="sign-in.forgot-password.open" to={ACCOUNT_PATH.forgotPassword}>
          {strings.account.forgotPassword.action}
        </ActionLink>
      </div>
    </AuthForm>
  );
}
