import type { ClearHistoryMutation } from '@features/settings/ports/ports';

export function idleClearHistory(): ReturnType<ClearHistoryMutation> {
  return {
    action: 'settings.clear_search_history',
    mutationFn: () => Promise.resolve(),
  };
}
