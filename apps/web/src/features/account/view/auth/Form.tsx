import { useId } from 'react';
import type { FormEvent, ReactNode } from 'react';

interface AuthFormProps {
  title: string;
  intro?: string;
  submitLabel: string;
  pendingLabel: string;
  pending: boolean;
  failure: string | null;
  onSubmit: () => void;
  children: ReactNode;
}

export function AuthForm({
  title,
  intro,
  submitLabel,
  pendingLabel,
  pending,
  failure,
  onSubmit,
  children,
}: AuthFormProps) {
  const titleId = useId();

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    if (!pending) onSubmit();
  }

  return (
    <form onSubmit={submit} noValidate aria-labelledby={titleId} className="grid gap-4">
      <h1 id={titleId}>{title}</h1>
      {intro !== undefined && <p className="muted">{intro}</p>}
      {children}
      {failure !== null && (
        <p role="alert" className="alert">
          {failure}
        </p>
      )}
      <button type="submit" disabled={pending} className="button button-primary">
        {pending ? pendingLabel : submitLabel}
      </button>
    </form>
  );
}
