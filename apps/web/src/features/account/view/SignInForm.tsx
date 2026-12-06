import { useId, useState } from 'react';
import type { FormEvent } from 'react';
import { NO_PROBLEMS, hasProblems, signInProblems } from '@features/account/core/signIn';
import type { Credentials } from '@shared/auth';

interface SignInFormProps {
  pending: boolean;
  failure: string | null;
  onSubmit: (credentials: Credentials) => void;
}

export function SignInForm({ pending, failure, onSubmit }: SignInFormProps) {
  const ids = useId();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [attempted, setAttempted] = useState(false);
  const problems = attempted ? signInProblems(email, password) : NO_PROBLEMS;

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    setAttempted(true);
    if (pending || hasProblems(signInProblems(email, password))) return;
    onSubmit({ email: email.trim(), password });
  }

  return (
    <form onSubmit={submit} noValidate aria-labelledby={`${ids}-title`} className="grid gap-4">
      <h1 id={`${ids}-title`}>Sign in</h1>
      <div className="grid gap-1">
        <label htmlFor={`${ids}-email`}>Email</label>
        <input
          id={`${ids}-email`}
          type="email"
          name="email"
          autoComplete="email"
          value={email}
          onChange={(event) => {
            setEmail(event.target.value);
          }}
          aria-invalid={problems.email !== null}
          aria-describedby={problems.email === null ? undefined : `${ids}-email-problem`}
          className="field"
        />
        {problems.email !== null && (
          <p id={`${ids}-email-problem`} className="problem">
            {problems.email}
          </p>
        )}
      </div>
      <div className="grid gap-1">
        <label htmlFor={`${ids}-password`}>Password</label>
        <input
          id={`${ids}-password`}
          type="password"
          name="password"
          autoComplete="current-password"
          value={password}
          onChange={(event) => {
            setPassword(event.target.value);
          }}
          aria-invalid={problems.password !== null}
          aria-describedby={problems.password === null ? undefined : `${ids}-password-problem`}
          className="field"
        />
        {problems.password !== null && (
          <p id={`${ids}-password-problem`} className="problem">
            {problems.password}
          </p>
        )}
      </div>
      {failure !== null && (
        <p role="alert" className="alert">
          {failure}
        </p>
      )}
      <button type="submit" disabled={pending} className="button button-primary">
        {pending ? 'Signing in…' : 'Sign in'}
      </button>
    </form>
  );
}
