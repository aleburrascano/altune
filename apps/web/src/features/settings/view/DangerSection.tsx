import { useClearHistory } from '@features/settings/view/useClearHistory';
import { ActionMessages, ConfirmDialog } from '@shared/ui';
import type { ReactNode } from 'react';
import { useState } from 'react';

interface DangerSectionProps {
  signOut: ReactNode;
}

export function DangerSection({ signOut }: DangerSectionProps) {
  const [asking, setAsking] = useState(false);
  const history = useClearHistory();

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
        Danger zone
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
          Clear search history
        </button>
      </div>
      <ActionMessages failure={null} notice={history.cleared ? 'Search history cleared.' : null} />
      <div>{signOut}</div>
      {asking && (
        <ConfirmDialog
          title="Clear search history?"
          message="Your recent searches will be deleted from this device and the server."
          confirmLabel="Clear"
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
