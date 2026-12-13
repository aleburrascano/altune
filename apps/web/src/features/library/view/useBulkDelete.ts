import { BULK_DELETE_CONCURRENCY, settleBounded } from '@features/library/core/bounded';
import { libraryKeys } from '@features/library/core/queries';
import type { LibraryTrack } from '@features/library/core/types';
import type { Selection } from '@features/library/view/useSelection';
import { useDeleteDanger } from '@features/library/view/useTrackActions';
import { strings } from '@generated/strings';
import type { FailureKind } from '@shared/failure';
import { failureKindOf } from '@shared/failure';
import {
  beginSelectionActionConfirmed,
  endSelectionActionFinished,
  recordEnded,
  recordStarted,
  useTelemetry,
} from '@shared/telemetry';
import { failureReason } from '@shared/ui';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useRef } from 'react';

const BULK_SUBJECT = 'bulk-delete';

interface Failed {
  readonly tracks: readonly LibraryTrack[];
  readonly kind: FailureKind;
}

export interface BulkDelete {
  readonly busy: boolean;
  readonly failure: string | null;
  run: () => void;
  reset: () => void;
}

export function useBulkDelete(selection: Selection, onDone: () => void): BulkDelete {
  const danger = useDeleteDanger();
  const telemetry = useTelemetry();
  const client = useQueryClient();
  const sending = useRef(false);
  const mutation = useMutation({
    mutationFn: async (tracks: readonly LibraryTrack[]): Promise<Failed | null> => {
      const results = await settleBounded(tracks, BULK_DELETE_CONCURRENCY, async (track) => {
        await danger.run(track);
      });
      const failed = tracks.filter((_, at) => results[at]?.status === 'rejected');
      const first = results.find((outcome) => outcome.status === 'rejected');
      return first === undefined ? null : { tracks: failed, kind: failureKindOf(first.reason) };
    },
    onSuccess: (failed) => {
      if (failed === null) {
        selection.cancel();
        onDone();
      } else {
        selection.keepOnly(failed.tracks);
      }
    },
    onSettled: (failedResult, error, tracks) => {
      sending.current = false;
      const confirmed = telemetry.journeys.take('selection_action_confirmed', BULK_SUBJECT);
      if (confirmed !== undefined) {
        const failedCount = error === null ? (failedResult?.tracks.length ?? 0) : tracks.length;
        recordEnded(
          telemetry,
          endSelectionActionFinished(confirmed, {
            all_items_done: failedCount === 0,
            items_requested: tracks.length,
            items_done: tracks.length - failedCount,
            items_failed: failedCount,
          }),
        );
      }
      return client.invalidateQueries({ queryKey: libraryKeys.all });
    },
  });
  const failed = mutation.data ?? null;
  return {
    busy: mutation.isPending,
    failure:
      failed === null
        ? null
        : strings.library.selection.delete.failed({
            count: failed.tracks.length,
            reason: failureReason(failed.kind),
          }),
    run: () => {
      if (sending.current) return;
      sending.current = true;
      recordStarted(
        telemetry,
        beginSelectionActionConfirmed(telemetry.journeyEnv, {
          kind: 'delete',
          items: selection.chosen.length,
        }),
        BULK_SUBJECT,
      );
      mutation.mutate(selection.chosen);
    },
    reset: mutation.reset,
  };
}
