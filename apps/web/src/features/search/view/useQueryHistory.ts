import type { HistoryEntry } from '@features/search/core/hit';
import { historyOptions, searchKeys } from '@features/search/core/queries';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useReportQueryFailure } from '@features/search/view/useDiscoverySignals';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import { buildSearchHistoryRead, useTelemetry } from '@shared/telemetry';
import { failureReason } from '@shared/ui';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

const NO_ENTRIES: readonly HistoryEntry[] = [];

export interface SearchHistoryControl {
  items: readonly HistoryEntry[];
  loading: boolean;
  loadFailed: boolean;
  reload: () => void;
  clear: () => void;
  clearing: boolean;
  clearFailure: string | null;
  record: (query: string) => void;
}

function useRecordMutation() {
  const { search } = useSearchPorts();
  const client = useQueryClient();
  const record = useMutation({
    mutationFn: (query: string) => search.recordHistory(query),
    onError: (error) => {
      warn('[search] recording a search failed', error);
    },
    onSettled: () => client.invalidateQueries({ queryKey: searchKeys.history }),
  });
  useReportQueryFailure(record.error, 'record_history');
  return record;
}

export function useRecordSearch(): (query: string) => void {
  return useRecordMutation().mutate;
}

export function useSearchHistory(): SearchHistoryControl {
  const { search } = useSearchPorts();
  const client = useQueryClient();
  const telemetry = useTelemetry();
  const list = useQuery(historyOptions(search));
  const listKey = historyOptions(search).queryKey;

  const record = useRecordMutation();

  const clear = useMutation({
    mutationFn: () => search.clearHistory(),
    onMutate: async () => {
      await client.cancelQueries({ queryKey: searchKeys.history });
      const before = client.getQueryData(listKey);
      client.setQueryData(listKey, NO_ENTRIES);
      return { before };
    },
    onError: (error, _variables, context) => {
      warn('[search] clearing the history failed', error);
      client.setQueryData(listKey, context?.before);
    },
    onSettled: async (_reply, error) => {
      await client.invalidateQueries({ queryKey: searchKeys.history });
      if (error !== null) return;
      telemetry.record(
        buildSearchHistoryRead({
          after_clear: true,
          reappeared: client.getQueryData(listKey)?.length ?? 0,
        }),
      );
    },
  });

  useReportQueryFailure(list.error, 'history');
  useReportQueryFailure(clear.error, 'clear_history');

  return {
    items: list.data ?? NO_ENTRIES,
    loading: list.isPending,
    loadFailed: list.isError && list.data === undefined,
    reload: () => {
      void list.refetch();
    },
    clear: () => {
      if (!clear.isPending) clear.mutate();
    },
    clearing: clear.isPending,
    clearFailure: clear.isError
      ? strings.search.recent.clear.failed({ reason: failureReason(failureKindOf(clear.error)) })
      : null,
    record: record.mutate,
  };
}
