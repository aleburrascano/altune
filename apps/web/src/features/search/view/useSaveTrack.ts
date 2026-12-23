import type { Hit } from '@features/search/core/hit';
import { toNewTrack } from '@features/search/core/newTrack';
import { saveStateOf } from '@features/search/core/owned';
import type { RowSource } from '@features/search/core/queries';
import { trackChanged } from '@features/search/core/queries';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import type { FailedAction } from '@features/search/view/useFailedActions';
import { useFailedActions } from '@features/search/view/useFailedActions';
import { useSaveJourneys } from '@features/search/view/useSaveJourneys';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import type { ActionName } from '@shared/telemetry';
import { failureReason } from '@shared/ui';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

const NO_KEYS: readonly string[] = [];

export interface SaveControl {
  isBusy: (hit: Hit) => boolean;
  save: (hit: Hit) => void;
  failed: readonly FailedAction[];
}

function saveKeyOf(hit: Hit): string {
  return hit.identityKey ?? hit.favoriteKey;
}

function saveFailureText(hit: Hit, error: unknown): string {
  return strings.search.save.item.failed({
    title: hit.title,
    reason: failureReason(failureKindOf(error)),
  });
}

function isRetry(hit: Hit): boolean {
  return saveStateOf(hit) === 'failed' && hit.ownedTrackId !== null;
}

export function saveActionOf(hit: Hit): ActionName {
  return isRetry(hit) ? 'acquisition.track.retry' : 'discover.result.add';
}

export function useSaveTrack(searchId: string | null, source: RowSource): SaveControl {
  const { library, downloads } = useSearchPorts();
  const client = useQueryClient();
  const [busy, setBusy] = useState(NO_KEYS);
  const journeys = useSaveJourneys(searchId, busy);
  const failures = useFailedActions();

  async function retry(hit: Hit, trackId: string): Promise<undefined> {
    const answer = await downloads.retry(trackId);
    if (answer.kind === 'started') return;
    failures.remember(
      saveKeyOf(hit),
      strings.download.retry.named.failed({ title: hit.title, reason: answer.why }),
    );
  }

  const mutation = useMutation({
    mutationFn: async (hit: Hit) => {
      if (isRetry(hit) && hit.ownedTrackId !== null) return retry(hit, hit.ownedTrackId);
      const track = toNewTrack(hit);
      const saved = await library.addTrack(track);
      journeys.requested(hit, track, saved.id);
      return saved.id;
    },
    onMutate: (hit) => {
      setBusy((keys) => [...keys, saveKeyOf(hit)]);
      failures.forget(saveKeyOf(hit));
    },
    onError: (error, hit) => {
      failures.remember(saveKeyOf(hit), saveFailureText(hit, error));
    },
    onSettled: async (savedId, error, hit) => {
      journeys.answered(saveKeyOf(hit), error);
      await trackChanged(client, source);
      setBusy((keys) => keys.filter((key) => key !== saveKeyOf(hit)));
      journeys.shown(saveKeyOf(hit), savedId, error);
    },
  });

  function begin(hit: Hit): void {
    if (isRetry(hit) && hit.ownedTrackId !== null) journeys.beginRetry(hit.ownedTrackId);
    else journeys.beginAdd(saveKeyOf(hit));
  }

  return {
    isBusy: (hit) => busy.includes(saveKeyOf(hit)),
    save: (hit) => {
      if (busy.includes(saveKeyOf(hit))) return;
      begin(hit);
      mutation.mutate(hit);
    },
    failed: failures.failed,
  };
}
