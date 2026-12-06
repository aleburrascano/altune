import { useState } from 'react';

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
        Sign out
      </button>
    );
  }

  return (
    <div role="group" aria-label="Confirm sign out" className="flex flex-wrap items-center gap-2">
      <p>Sign out of Altune?</p>
      <button type="button" className={BUTTON_CLASS} disabled={pending} onClick={onConfirm}>
        {pending ? 'Signing out…' : 'Sign out'}
      </button>
      <button
        type="button"
        className={BUTTON_CLASS}
        disabled={pending}
        onClick={() => {
          setAsking(false);
        }}
      >
        Cancel
      </button>
      {failed && (
        <p role="alert" className="alert">
          {SIGN_OUT_FAILURE_TEXT}
        </p>
      )}
    </div>
  );
}
