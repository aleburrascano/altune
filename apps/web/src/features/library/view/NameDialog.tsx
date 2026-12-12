import { checkName, MAX_NAME_BYTES } from '@features/library/core/playlistRules';
import { strings } from '@generated/strings';
import { ActionButton, SubmitButton } from '@shared/actions';
import { Dialog } from '@shared/ui';
import type { FormEvent } from 'react';
import { useId, useState } from 'react';

interface NameDialogProps {
  title: string;
  initial: string;
  submitLabel: string;
  busy: boolean;
  failure: string | null;
  onSubmit: (name: string) => void;
  onClose: () => void;
}

export function NameDialog({
  title,
  initial,
  submitLabel,
  busy,
  failure,
  onSubmit,
  onClose,
}: NameDialogProps) {
  const ids = useId();
  const [text, setText] = useState(initial);
  const [problem, setProblem] = useState<string | null>(null);

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    if (busy) return;
    const checked = checkName(text, initial === '' ? null : initial);
    if (checked.ok) {
      setProblem(null);
      onSubmit(checked.name);
    } else {
      setProblem(checked.problem);
    }
  }

  const message = problem ?? failure;
  return (
    <Dialog title={title} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4" noValidate>
        <div className="grid gap-1">
          <label htmlFor={`${ids}-name`}>{strings.library.name.field.title}</label>
          <input
            id={`${ids}-name`}
            type="text"
            className="field"
            maxLength={MAX_NAME_BYTES}
            value={text}
            aria-invalid={message !== null}
            aria-describedby={message === null ? undefined : `${ids}-problem`}
            onChange={(event) => {
              setText(event.target.value);
              setProblem(null);
            }}
          />
          {message !== null && (
            <p id={`${ids}-problem`} role="alert" className="problem">
              {message}
            </p>
          )}
        </div>
        <div className="dialog-actions">
          <ActionButton action="playlists.name.cancel" className="button" onAct={onClose}>
            {strings.common.cancel.action}
          </ActionButton>
          <SubmitButton className="button button-primary" disabled={busy}>
            {busy ? strings.library.name.saving.status : submitLabel}
          </SubmitButton>
        </div>
      </form>
    </Dialog>
  );
}
