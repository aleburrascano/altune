import { parseTrackNumber } from '@features/library/core/playlistRules';
import { strings } from '@generated/strings';
import { ActionButton, SubmitButton } from '@shared/actions';
import { Dialog } from '@shared/ui';
import type { FormEvent } from 'react';
import { useId, useState } from 'react';

interface SetNumberDialogProps {
  subject: string;
  initial: number | null;
  busy: boolean;
  failure: string | null;
  onSubmit: (trackNumber: number) => void;
  onClose: () => void;
}

export function SetNumberDialog({
  subject,
  initial,
  busy,
  failure,
  onSubmit,
  onClose,
}: SetNumberDialogProps) {
  const ids = useId();
  const [text, setText] = useState(initial === null ? '' : String(initial));
  const parsed = parseTrackNumber(text);

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    if (busy || parsed === null) return;
    onSubmit(parsed);
  }

  return (
    <Dialog title={strings.library.track.number.title} subtitle={subject} onClose={onClose}>
      <form onSubmit={submit} className="stack" noValidate>
        <div className="form-field">
          <label htmlFor={`${ids}-number`}>{strings.library.track.number.title}</label>
          <input
            id={`${ids}-number`}
            type="text"
            inputMode="numeric"
            className="field"
            value={text}
            aria-invalid={failure !== null}
            aria-describedby={failure === null ? undefined : `${ids}-problem`}
            onChange={(event) => {
              setText(event.target.value);
            }}
          />
          {failure !== null && (
            <p id={`${ids}-problem`} role="alert" className="problem">
              {failure}
            </p>
          )}
        </div>
        <div className="dialog-actions">
          <ActionButton
            action="library-browse.track-number.cancel"
            className="btn btn-quiet"
            onAct={onClose}
          >
            {strings.common.cancel.action}
          </ActionButton>
          <SubmitButton className="btn btn-primary" disabled={busy || parsed === null}>
            {busy ? strings.library.name.saving.status : strings.library.track.number.action}
          </SubmitButton>
        </div>
      </form>
    </Dialog>
  );
}
