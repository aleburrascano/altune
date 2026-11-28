import { useQueryClient, type UseMutationOptions } from '@tanstack/react-query';

import { useAppMutation } from '@shared/query';
import { clearMutationOptions } from '@features/searchHistory/core/clearHistory';
import { useSearchHistoryPort } from '@features/searchHistory/view/SearchHistoryProvider';

type ClearSearchHistoryOptions = {
  action: string;
  retryOptions: Pick<UseMutationOptions<void>, 'retry' | 'retryDelay'>;
};

export function useClearSearchHistory({ action, retryOptions }: ClearSearchHistoryOptions) {
  const queryClient = useQueryClient();
  const port = useSearchHistoryPort();
  return useAppMutation({ action, ...clearMutationOptions(queryClient, port), ...retryOptions });
}
