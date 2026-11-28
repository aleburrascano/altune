import type { ClearHistoryState } from '@features/settings/core/dangerZoneActions';

const idleHistory: ClearHistoryState = {
  isPending: false,
  isError: false,
  isSuccess: false,
  error: null,
  mutate: () => undefined,
};

export function idleClearHistory(): ClearHistoryState {
  return idleHistory;
}
