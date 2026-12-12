import { useBackfill } from '@features/settings/view/useBackfill';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { ActionMessages } from '@shared/ui';

export function LibrarySection() {
  const backfill = useBackfill();
  return (
    <section className="grid gap-2" aria-labelledby="settings-library-title">
      <h2 id="settings-library-title" className="section-title">
        {strings.settings.library.title}
      </h2>
      <p className="muted">{strings.settings.featured.body}</p>
      <div>
        <ActionButton
          action="settings.backfill.run"
          className="button"
          disabled={backfill.running}
          aria-busy={backfill.running}
          onGuardedAct={backfill.run}
        >
          {backfill.running
            ? strings.settings.featured.running.status
            : strings.settings.featured.action}
        </ActionButton>
      </div>
      <ActionMessages failure={backfill.failure} notice={backfill.notice} />
    </section>
  );
}
