import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { useState } from 'react';

interface SignOutPromptProps {
  pending: boolean;
  failed: boolean;
  onConfirm: () => void;
}

const BUTTON_CLASS = 'button';

export function SignOutPrompt({ pending, failed, onConfirm }: SignOutPromptProps) {
  const [asking, setAsking] = useState(false);

  if (!asking) {
    return (
      <ActionButton
        action="settings.sign-out.open"
        className={BUTTON_CLASS}
        onAct={() => {
          setAsking(true);
        }}
      >
        {strings.account.signOut.action}
      </ActionButton>
    );
  }

  return (
    <fieldset
      aria-label={strings.account.signOut.dialog.label}
      className="flex flex-wrap items-center gap-2"
    >
      <p>{strings.account.signOut.confirm}</p>
      <ActionButton
        action="settings.sign-out.tap"
        className={BUTTON_CLASS}
        disabled={pending}
        onGuardedAct={onConfirm}
      >
        {pending ? strings.account.signOut.pending.status : strings.account.signOut.action}
      </ActionButton>
      <ActionButton
        action="settings.sign-out.cancel"
        className={BUTTON_CLASS}
        disabled={pending}
        onAct={() => {
          setAsking(false);
        }}
      >
        {strings.common.cancel.action}
      </ActionButton>
      {failed && (
        <p role="alert" className="alert">
          {strings.account.signOut.failed}
        </p>
      )}
    </fieldset>
  );
}
