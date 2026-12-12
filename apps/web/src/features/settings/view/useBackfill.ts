import { backfillSummary, backfillWholeLibrary } from '@features/settings/core/backfill';
import { useSettingsPorts } from '@features/settings/view/SettingsProvider';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import {
  beginBackfillTapped,
  endBackfillFinished,
  holdStarted,
  recordEnded,
  useTelemetry,
} from '@shared/telemetry';
import { failureReason } from '@shared/ui';
import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';

const BACKFILL_SUBJECT = 'settings';

export interface BackfillControl {
  readonly running: boolean;
  readonly notice: string | null;
  readonly failure: string | null;
  readonly run: () => void;
}

export function useBackfill(): BackfillControl {
  const { settings, libraryChanged } = useSettingsPorts();
  const telemetry = useTelemetry();
  const perform = usePerformAction();
  const sending = useRef(false);
  const mutation = useMutation({
    mutationFn: () => backfillWholeLibrary(settings),
    onSuccess: libraryChanged,
    onError: (error) => {
      warn('[settings] resolving featured artists failed', error);
    },
    onSettled: (total) => {
      sending.current = false;
      const tapped = telemetry.journeys.take('backfill_tapped', BACKFILL_SUBJECT);
      if (tapped === undefined) return;
      recordEnded(
        telemetry,
        endBackfillFinished(
          tapped,
          total === undefined
            ? { outcome: 'failed' }
            : { outcome: 'done', updated: total.updated, scanned: total.scanned },
        ),
      );
    },
  });
  return {
    running: mutation.isPending,
    notice: mutation.isSuccess ? backfillSummary(mutation.data) : null,
    failure: mutation.isError
      ? strings.settings.featured.failed({ reason: failureReason(failureKindOf(mutation.error)) })
      : null,
    run: () => {
      if (sending.current) return;
      sending.current = true;
      const started = beginBackfillTapped(telemetry.journeyEnv, {
        rerun: mutation.status !== 'idle',
      });
      perform('settings.backfill.run', holdStarted(telemetry, started, BACKFILL_SUBJECT));
      mutation.mutate();
    },
  };
}
