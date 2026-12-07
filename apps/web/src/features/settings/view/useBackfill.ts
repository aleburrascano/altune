import { useMutation } from '@tanstack/react-query';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import { failureText } from '@shared/ui';
import { backfillSummary, backfillWholeLibrary } from '@features/settings/core/backfill';
import { useSettingsPorts } from '@features/settings/view/SettingsProvider';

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
      ? failureText('resolve featured artists', failureKindOf(mutation.error))
      : null,
    run: () => {
      if (!mutation.isPending) mutation.mutate();
    },
  };
}
