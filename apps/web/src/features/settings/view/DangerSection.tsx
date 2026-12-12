import { useClearHistory } from '@features/settings/view/useClearHistory';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { ActionMessages, ConfirmDialog } from '@shared/ui';
import type { ReactNode } from 'react';
import { useState } from 'react';

interface DangerSectionProps {
  signOut: ReactNode;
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
        <button
          type="button"
          className="button button-danger"
          disabled={history.clearing}
          onClick={() => {
            setAsking(true);
          }}
        >
          {strings.settings.clearHistory.action}
        </button>
      </div>
      <ActionMessages
        failure={null}
        notice={history.cleared ? strings.library.searchHistory.cleared.status : null}
      />
      <div
        role="presentation"
        onClickCapture={() => {
          perform('settings.sign-out.tap');
        }}
      >
        {signOut}
      </div>
      {asking && (
        <ConfirmDialog
          title={strings.settings.clearHistory.confirm.title}
          message={strings.settings.clearHistory.confirm.body}
          confirmLabel={strings.settings.clearHistory.confirm.action}
          busy={history.clearing}
          failure={history.failure}
          onConfirm={() => {
            history.clear(done);
          }}
          onClose={cancel}
        />
      )}
    </section>
  );
}
