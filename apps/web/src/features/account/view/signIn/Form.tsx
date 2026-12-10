import { useState } from 'react';
import { Link } from 'react-router-dom';
import { NO_PROBLEMS, hasProblems, signInProblems } from '@features/account/core/signIn';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { AuthForm } from '@features/account/view/auth/Form';
import { FormField } from '@features/account/view/FormField';
import type { Credentials } from '@shared/auth';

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
      title="Sign in"
      submitLabel="Sign in"
      pendingLabel="Signing in…"
      pending={pending}
      failure={failure}
      onSubmit={submit}
    >
      <FormField
        label="Email"
        type="email"
        autoComplete="email"
        value={email}
        problem={problems.email}
        onChange={setEmail}
      />
      <FormField
        label="Password"
        type="password"
        autoComplete="current-password"
        value={password}
        problem={problems.password}
        onChange={setPassword}
      />
      <Link to={ACCOUNT_PATH.forgotPassword}>Forgot password?</Link>
    </AuthForm>
  );
}
