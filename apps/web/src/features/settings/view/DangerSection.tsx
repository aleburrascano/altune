import {
  SettingOutcome,
  SettingRow,
  SettingSection,
  useRowIds,
} from '@features/settings/view/SettingRow';
import { useClearHistory } from '@features/settings/view/useClearHistory';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { ConfirmDialog } from '@shared/ui';
import { useState } from 'react';

export function DangerSection() {
  const [asking, setAsking] = useState(false);
  const history = useClearHistory();
  const ids = useRowIds();

  function done(): void {
    setAsking(false);
  }

  function cancel(): void {
    setAsking(false);
    history.reset();
  }

  return (
    <SettingSection title={strings.settings.danger.title}>
      <SettingRow
        label={strings.settings.clearHistory.action}
        help={strings.settings.clearHistory.confirm.body}
        outcome={
          <SettingOutcome
            failure={null}
            notice={history.cleared ? strings.library.searchHistory.cleared.status : null}
          />
        }
        {...ids}
      >
        <ActionButton
          action="settings.clear-history.open"
          className="btn btn-danger"
          disabled={history.clearing}
          onAct={() => {
            setAsking(true);
          }}
        >
          <Icon name="erase" />
          {strings.settings.clearHistory.action}
        </ActionButton>
      </SettingRow>
      {asking && (
        <ConfirmDialog
          title={strings.settings.clearHistory.confirm.title}
          message={strings.settings.clearHistory.confirm.body}
          confirmLabel={strings.settings.clearHistory.confirm.action}
          busy={history.clearing}
          failure={history.failure}
          confirmAction="settings.clear-history.confirm"
          cancelAction="settings.clear-history.cancel"
          onConfirm={() => {
            history.clear(done);
          }}
          onClose={cancel}
        />
      )}
    </SettingSection>
  );
}
