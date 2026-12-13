import { SubmitButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { FormEvent, ReactNode } from 'react';
import { useId } from 'react';

const NOTICE_ICON_PX = 18;
const SPINNER_PX = 16;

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
    <form
      onSubmit={submit}
      noValidate
      aria-labelledby={titleId}
      aria-busy={pending}
      className="auth-form stack"
    >
      <div className="stack auth-head">
        <h1 id={titleId}>{title}</h1>
        {intro !== undefined && <p className="muted">{intro}</p>}
      </div>
      {failure !== null && (
        <div role="alert" className="notice bad">
          <Icon name="errorCircle" size={NOTICE_ICON_PX} />
          <div className="notice-body">
            <span>{failure}</span>
          </div>
        </div>
      )}
      {children}
      <SubmitButton disabled={pending} className="btn btn-primary">
        {pending && (
          <span className="spin">
            <Icon name="retry" size={SPINNER_PX} />
          </span>
        )}
        {pending ? pendingLabel : submitLabel}
      </SubmitButton>
    </form>
  );
}
