import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import type { Hit } from '@features/search/core/hit';
import { toNewTrack } from '@features/search/core/newTrack';
import { saveStateOf } from '@features/search/core/owned';
import { searchKeys } from '@features/search/core/queries';
import { failureText } from '@features/search/core/failureText';
import { useSearchPorts } from '@features/search/view/SearchProvider';

const NO_KEYS: readonly string[] = [];

export interface SaveControl {
  isBusy: (hit: Hit) => boolean;
  save: (hit: Hit) => void;
  failure: string | null;
}

function saveKeyOf(hit: Hit): string {
  return hit.identityKey ?? hit.favoriteKey;
}

export function useSaveTrack(): SaveControl {
  const { library } = useSearchPorts();
  const client = useQueryClient();
  const [busy, setBusy] = useState(NO_KEYS);

  const mutation = useMutation({
    mutationFn: async (hit: Hit) => {
      if (saveStateOf(hit) === 'failed' && hit.ownedTrackId !== null) {
        await library.retryDownload(hit.ownedTrackId);
        return;
      }
      await library.addTrack(toNewTrack(hit));
    },
    onMutate: (hit) => {
      setBusy((keys) => [...keys, saveKeyOf(hit)]);
    },
    onError: (error) => {
      warn('[search] saving a track failed', error);
    },
    onSettled: async (_reply, _error, hit) => {
      await client.invalidateQueries({ queryKey: searchKeys.all });
      setBusy((keys) => keys.filter((key) => key !== saveKeyOf(hit)));
    },
  });

  return {
    isBusy: (hit) => busy.includes(saveKeyOf(hit)),
    save: (hit) => {
      if (!busy.includes(saveKeyOf(hit))) mutation.mutate(hit);
    },
    failure: mutation.isError
      ? failureText(
          saveStateOf(mutation.variables) === 'failed' ? 'retry' : 'save',
          failureKindOf(mutation.error),
        )
      : null,
  };
}
