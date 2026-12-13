import {
  SettingOutcome,
  SettingRow,
  SettingSection,
  useRowIds,
} from '@features/settings/view/SettingRow';
import { useBackfill } from '@features/settings/view/useBackfill';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

export function LibrarySection() {
  const backfill = useBackfill();
  const ids = useRowIds();
  return (
    <SettingSection title={strings.settings.library.title}>
      <SettingRow
        label={strings.settings.featured.title}
        help={strings.settings.featured.body}
        outcome={<SettingOutcome failure={backfill.failure} notice={backfill.notice} />}
        {...ids}
      >
        <ActionButton
          action="settings.backfill.run"
          className="btn"
          disabled={backfill.running}
          aria-busy={backfill.running}
          onGuardedAct={backfill.run}
        >
          {backfill.running
            ? strings.settings.featured.running.status
            : strings.settings.featured.action}
        </ActionButton>
      </SettingRow>
    </SettingSection>
  );
}
