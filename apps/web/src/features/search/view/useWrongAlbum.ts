import type { Hit } from '@features/search/core/hit';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useOriginId } from '@features/search/view/useOriginId';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { failureReason } from '@shared/ui';
import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';

export interface WrongAlbumControl {
  state: 'idle' | 'sending' | 'reported';
  failure: string | null;
  report: () => void;
}

export function useWrongAlbum(hit: Hit): WrongAlbumControl {
  const { detail } = useSearchPorts();
  const [eventId] = useState(() => crypto.randomUUID());
  const searchId = useOriginId();
  const mutation = useMutation({
    mutationFn: () =>
      detail.reportWrongAlbum({
        eventId,
        searchId,
        kind: hit.kind,
        provider: hit.sources[0]?.provider ?? null,
        externalId: hit.sources[0]?.externalId ?? null,
        resultSignature: hit.resultSignature,
      }),
  });
  function stateOf(): WrongAlbumControl['state'] {
    if (mutation.isPending) return 'sending';
    return mutation.isSuccess ? 'reported' : 'idle';
  }
  return {
    state: stateOf(),
    failure: mutation.isError
      ? strings.search.wrongAlbum.failed({ reason: failureReason(failureKindOf(mutation.error)) })
      : null,
    report: () => {
      if (!mutation.isPending && !mutation.isSuccess) mutation.mutate();
    },
  };
}
