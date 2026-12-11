import { useState } from 'react';
import { strings } from '@generated/strings';

interface SignOutPromptProps {
  pending: boolean;
  failed: boolean;
  onConfirm: () => void;
}

const BUTTON_CLASS = 'button';

const SIGN_OUT_FAILURE_TEXT = "Couldn't sign you out. Try again.";

export function SignOutPrompt({ pending, failed, onConfirm }: SignOutPromptProps) {
  const [asking, setAsking] = useState(false);

  if (!asking) {
    return (
      <button
        type="button"
        className={BUTTON_CLASS}
        onClick={() => {
          setAsking(true);
        }}
      >
        {strings.account.signOut.action}
      </button>
    );
  }

  return (
    <div
      role="group"
      aria-label={strings.account.signOut.dialog.label}
      className="flex flex-wrap items-center gap-2"
    >
      <p>{strings.account.signOut.confirm}</p>
      <button type="button" className={BUTTON_CLASS} disabled={pending} onClick={onConfirm}>
        {pending ? strings.account.signOut.pending.status : strings.account.signOut.action}
      </button>
      <button
        type="button"
        className={BUTTON_CLASS}
        disabled={pending}
        onClick={() => {
          setAsking(false);
        }}
      >
        {strings.common.cancel.action}
      </button>
      {failed && (
        <p role="alert" className="alert">
          {SIGN_OUT_FAILURE_TEXT}
        </p>
      )}
    </div>
  );
}
