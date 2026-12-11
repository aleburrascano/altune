import { backfillSummary, backfillWholeLibrary } from '@features/settings/core/backfill';
import { useSettingsPorts } from '@features/settings/view/SettingsProvider';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import { failureReason } from '@shared/ui';
import { useMutation } from '@tanstack/react-query';

export interface BackfillControl {
  readonly running: boolean;
  readonly notice: string | null;
  readonly failure: string | null;
  readonly run: () => void;
}

export function useBackfill(): BackfillControl {
  const { settings, libraryChanged } = useSettingsPorts();
  const mutation = useMutation({
    mutationFn: () => backfillWholeLibrary(settings),
    onSuccess: libraryChanged,
    onError: (error) => {
      warn('[settings] resolving featured artists failed', error);
    },
  });
  return {
    running: mutation.isPending,
    notice: mutation.isSuccess ? backfillSummary(mutation.data) : null,
    failure: mutation.isError
      ? strings.settings.featured.failed({ reason: failureReason(failureKindOf(mutation.error)) })
      : null,
    run: () => {
      if (!mutation.isPending) mutation.mutate();
    },
  };
}
