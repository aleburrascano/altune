import type { SaveState } from '@features/search/core/owned';
import { saveActionable, saveLabel, saveText } from '@features/search/core/owned';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { ActionName } from '@shared/telemetry';

const ICON_PX = 16;

interface SaveActionProps {
  title: string;
  state: SaveState;
  busy: boolean;
  action: ActionName;
  large: boolean;
  primary?: boolean;
  onSave: () => void;
}

export function SaveAction({
  title,
  state,
  busy,
  action,
  large,
  primary = false,
  onSave,
}: SaveActionProps) {
  const shown = busy ? 'saving' : state;
  if (!saveActionable(shown)) {
    const saving = shown === 'saving';
    return (
      <span className={`pill hit-save ${saving ? 'busy' : 'ok'}`}>
        <Icon name={saving ? 'retry' : 'checkCircleFilled'} size={ICON_PX} />
        {saveText(shown)}
      </span>
    );
  }
  const classes = ['btn'];
  if (!large) classes.push('btn-sm');
  if (primary) classes.push('btn-primary');
  else if (shown === 'failed') classes.push('btn-danger');
  return (
    <ActionButton
      action={action}
      className={classes.join(' ')}
      aria-label={saveLabel(shown, title)}
      onGuardedAct={onSave}
    >
      <Icon name={shown === 'failed' ? 'retry' : 'download'} size={ICON_PX} />
      {saveText(shown)}
    </ActionButton>
  );
}
