import { useMutation } from '@tanstack/react-query';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import { failureText } from '@shared/ui';
import { useSettingsPorts } from '@features/settings/view/SettingsProvider';

export interface ClearHistoryControl {
  readonly clearing: boolean;
  readonly cleared: boolean;
  readonly failure: string | null;
  readonly clear: (onDone: () => void) => void;
  readonly reset: () => void;
}

export function useClearHistory(): ClearHistoryControl {
  const { settings, historyCleared } = useSettingsPorts();
  const mutation = useMutation({
    mutationFn: () => settings.clearSearchHistory(),
    onSuccess: historyCleared,
    onError: (error) => {
      warn('[settings] clearing the search history failed', error);
    },
  });
  return {
    clearing: mutation.isPending,
    cleared: mutation.isSuccess,
    failure: mutation.isError
      ? failureText('clear your search history', failureKindOf(mutation.error))
      : null,
    clear: (onDone) => {
      if (!mutation.isPending) mutation.mutate(undefined, { onSuccess: onDone });
    },
    reset: mutation.reset,
  };
}
