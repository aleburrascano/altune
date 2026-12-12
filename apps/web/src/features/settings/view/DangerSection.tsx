import { useClearHistory } from '@features/settings/view/useClearHistory';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import { ActionMessages, ConfirmDialog } from '@shared/ui';
import type { ReactNode } from 'react';
import { useState } from 'react';

interface DangerSectionProps {
  signOut: (confirmed: () => void) => ReactNode;
}

export function DangerSection({ signOut }: DangerSectionProps) {
  const [asking, setAsking] = useState(false);
  const history = useClearHistory();
  const perform = usePerformAction();

  function done(): void {
    setAsking(false);
  }

  function cancel(): void {
    setAsking(false);
    history.reset();
  }

  return (
    <section className="grid gap-2" aria-labelledby="settings-danger-title">
      <h2 id="settings-danger-title" className="section-title">
        {strings.settings.danger.title}
      </h2>
      <div>
        <ActionButton
          action="settings.clear-history.open"
          className="button button-danger"
          disabled={history.clearing}
          onAct={() => {
            setAsking(true);
          }}
        >
          {strings.settings.clearHistory.action}
        </ActionButton>
      </div>
      <ActionMessages
        failure={null}
        notice={history.cleared ? strings.library.searchHistory.cleared.status : null}
      />
      <div>
        {signOut(() => {
          perform('settings.sign-out.tap');
        })}
      </div>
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
    </section>
  );
}
