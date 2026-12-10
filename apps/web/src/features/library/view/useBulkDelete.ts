import { useMutation, useQueryClient } from '@tanstack/react-query';
import { failureKindOf } from '@shared/failure';
import type { FailureKind } from '@shared/failure';
import { failureText } from '@shared/ui';
import { BULK_DELETE_CONCURRENCY, settleBounded } from '@features/library/core/bounded';
import { libraryKeys } from '@features/library/core/queries';
import type { LibraryTrack } from '@features/library/core/types';
import type { Selection } from '@features/library/view/useSelection';
import { useDeleteDanger } from '@features/library/view/useTrackActions';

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
  const client = useQueryClient();
  const mutation = useMutation({
    mutationFn: async (tracks: readonly LibraryTrack[]): Promise<Failed | null> => {
      const results = await settleBounded(tracks, BULK_DELETE_CONCURRENCY, (track) =>
        danger.run(track),
      );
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
    onSettled: () => client.invalidateQueries({ queryKey: libraryKeys.all }),
  });
  const failed = mutation.data ?? null;
  return {
    busy: mutation.isPending,
    failure:
      failed === null
        ? null
        : failureText(`delete ${String(failed.tracks.length)} of the tracks`, failed.kind),
    run: () => {
      if (!mutation.isPending) mutation.mutate(selection.chosen);
    },
    reset: mutation.reset,
  };
}
