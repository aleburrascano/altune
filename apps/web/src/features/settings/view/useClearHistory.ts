import { useSettingsPorts } from '@features/settings/view/SettingsProvider';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import {
  beginClearHistoryConfirmed,
  endHistoryClearFinished,
  holdStarted,
  recordEnded,
  useTelemetry,
} from '@shared/telemetry';
import { failureReason } from '@shared/ui';
import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';

const CLEAR_SUBJECT = 'settings';

export interface ClearHistoryControl {
  readonly clearing: boolean;
  readonly cleared: boolean;
  readonly failure: string | null;
  readonly clear: (onDone: () => void) => void;
  readonly reset: () => void;
}

export function useClearHistory(): ClearHistoryControl {
  const { settings, historyCleared } = useSettingsPorts();
  const telemetry = useTelemetry();
  const perform = usePerformAction();
  const sending = useRef(false);
  const mutation = useMutation({
    mutationFn: () => settings.clearSearchHistory(),
    onSuccess: historyCleared,
    onError: (error) => {
      warn('[settings] clearing the search history failed', error);
    },
    onSettled: (_reply, error) => {
      sending.current = false;
      const confirmed = telemetry.journeys.take('clear_history_confirmed', CLEAR_SUBJECT);
      if (confirmed === undefined) return;
      recordEnded(
        telemetry,
        endHistoryClearFinished(confirmed, { outcome: error === null ? 'cleared' : 'failed' }),
      );
    },
  });
  return {
    clearing: mutation.isPending,
    cleared: mutation.isSuccess,
    failure: mutation.isError
      ? strings.settings.clearHistory.failed({
          reason: failureReason(failureKindOf(mutation.error)),
        })
      : null,
    clear: (onDone) => {
      if (sending.current) return;
      sending.current = true;
      perform(
        'settings.history.clear',
        holdStarted(telemetry, beginClearHistoryConfirmed(telemetry.journeyEnv), CLEAR_SUBJECT),
      );
      mutation.mutate(undefined, { onSuccess: onDone });
    },
    reset: mutation.reset,
  };
}
