import { useBackfill } from '@features/settings/view/useBackfill';
import { ActionMessages } from '@shared/ui';

export function LibrarySection() {
  const backfill = useBackfill();
  return (
    <section className="grid gap-2" aria-labelledby="settings-library-title">
      <h2 id="settings-library-title" className="section-title">
        Library
      </h2>
      <p className="muted">
        Looks through your library for tracks that credit featured artists and links them up.
      </p>
      <div>
        <button
          type="button"
          className="button"
          disabled={backfill.running}
          aria-busy={backfill.running}
          onClick={backfill.run}
        >
          {backfill.running ? 'Resolving…' : 'Resolve featured artists'}
        </button>
      </div>
      <ActionMessages failure={backfill.failure} notice={backfill.notice} />
    </section>
  );
}
