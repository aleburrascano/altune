import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { useState } from 'react';

const ERROR_ICON_PX = 16;

interface SignOutPromptProps {
  pending: boolean;
  failed: boolean;
  onConfirm: () => void;
}

export function SignOutPrompt({ pending, failed, onConfirm }: SignOutPromptProps) {
  const [asking, setAsking] = useState(false);

  if (!asking) {
    return (
      <ActionButton
        action="settings.sign-out.open"
        className="btn"
        onAct={() => {
          setAsking(true);
        }}
      >
        <Icon name="signOut" />
        {strings.account.signOut.action}
      </ActionButton>
    );
  }

  return (
    <fieldset aria-label={strings.account.signOut.dialog.label} className="so-confirm">
      <p className="label">{strings.account.signOut.confirm}</p>
      {failed && (
        <p role="alert" className="set-error">
          <Icon name="errorCircle" size={ERROR_ICON_PX} />
          <span>{strings.account.signOut.failed}</span>
        </p>
      )}
      <div className="row">
        <ActionButton
          action="settings.sign-out.tap"
          className="btn btn-danger"
          disabled={pending}
          onGuardedAct={onConfirm}
        >
          {pending ? strings.account.signOut.pending.status : strings.account.signOut.action}
        </ActionButton>
        <ActionButton
          action="settings.sign-out.cancel"
          className="btn btn-quiet"
          disabled={pending}
          onAct={() => {
            setAsking(false);
          }}
        >
          {strings.common.cancel.action}
        </ActionButton>
      </div>
    </fieldset>
  );
}
