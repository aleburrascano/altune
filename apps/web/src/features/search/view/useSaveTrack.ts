import type { Hit } from '@features/search/core/hit';
import { toNewTrack } from '@features/search/core/newTrack';
import { saveStateOf } from '@features/search/core/owned';
import { searchKeys } from '@features/search/core/queries';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import type { FailedAction } from '@features/search/view/useFailedActions';
import { useFailedActions } from '@features/search/view/useFailedActions';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import type { ActionName } from '@shared/telemetry';
import {
  beginAddTapped,
  beginRetryTapped,
  endRowShowsAdded,
  endTrackCreatedResponse,
  endTrackRowShown,
  holdCopy,
  holdSaveRequested,
  holdStarted,
  libraryAddEvent,
  recordEnded,
  rollbackReasonOf,
  saveSubject,
  timeUntil,
  useTelemetry,
} from '@shared/telemetry';
import { failureReason } from '@shared/ui';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';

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
  const words = isRetry(hit)
    ? strings.search.save.retry.item.failed
    : strings.search.save.item.failed;
  return words({ title: hit.title, reason: failureReason(failureKindOf(error)) });
}

function isRetry(hit: Hit): boolean {
  return saveStateOf(hit) === 'failed' && hit.ownedTrackId !== null;
}

export function saveActionOf(hit: Hit): ActionName {
  return isRetry(hit) ? 'acquisition.track.retry' : 'discover.result.add';
}

export function useSaveTrack(searchId: string | null): SaveControl {
  const { library } = useSearchPorts();
  const client = useQueryClient();
  const telemetry = useTelemetry();
  const perform = usePerformAction();
  const [busy, setBusy] = useState(NO_KEYS);
  const shown = useRef(new Map<string, () => void>());
  const failures = useFailedActions();

  useEffect(() => {
    for (const key of busy) {
      shown.current.get(key)?.();
      shown.current.delete(key);
    }
  }, [busy]);

  const mutation = useMutation({
    mutationFn: async (hit: Hit) => {
      if (isRetry(hit) && hit.ownedTrackId !== null) {
        await library.retryDownload(hit.ownedTrackId);
        return undefined;
      }
      const track = toNewTrack(hit);
      const saved = await library.addTrack(track);
      telemetry.record(holdSaveRequested(telemetry, saved.id));
      telemetry.record(
        libraryAddEvent(searchId, {
          provider: hit.sources[0]?.provider ?? null,
          externalId: hit.sources[0]?.externalId ?? null,
          year: track.year,
          resultSignature: hit.resultSignature,
        }),
      );
      return saved.id;
    },
    onMutate: (hit) => {
      setBusy((keys) => [...keys, saveKeyOf(hit)]);
      failures.forget(saveKeyOf(hit));
    },
    onError: (error, hit) => {
      warn('[search] saving a track failed', error);
      failures.remember(saveKeyOf(hit), saveFailureText(hit, error));
    },
    onSettled: async (savedId, error, hit) => {
      const created = telemetry.journeys.take('add_tapped', `${saveKeyOf(hit)}#created`);
      if (created !== undefined) {
        recordEnded(
          telemetry,
          endTrackCreatedResponse(
            created,
            error === null
              ? { confirmed: true, rollback_reason: 'none' }
              : { confirmed: false, rollback_reason: rollbackReasonOf(error) },
            searchId ?? undefined,
          ),
        );
      }
      await client.invalidateQueries({ queryKey: searchKeys.all });
      setBusy((keys) => keys.filter((key) => key !== saveKeyOf(hit)));
      const tapped = telemetry.journeys.take('add_tapped', saveKeyOf(hit));
      if (tapped !== undefined && error === null) recordEnded(telemetry, endRowShowsAdded(tapped));
      const row =
        savedId === undefined || error !== null
          ? undefined
          : telemetry.journeys.take('track_save_requested', saveSubject(savedId, 'row'));
      if (row !== undefined) recordEnded(telemetry, endTrackRowShown(row));
    },
  });

  function begin(hit: Hit): void {
    if (isRetry(hit) && hit.ownedTrackId !== null) {
      perform(
        'acquisition.track.retry',
        holdStarted(telemetry, beginRetryTapped(telemetry.journeyEnv), hit.ownedTrackId),
      );
      return;
    }
    const added =
      searchId === null
        ? beginAddTapped(telemetry.journeyEnv)
        : beginAddTapped(telemetry.journeyEnv, searchId);
    holdCopy(telemetry, added, `${saveKeyOf(hit)}#created`);
    const rendered = new Promise<void>((resolve) => {
      shown.current.set(saveKeyOf(hit), resolve);
    });
    timeUntil(added.journey, 'tap_to_state_ms', rendered);
    perform('discover.result.add', holdStarted(telemetry, added, saveKeyOf(hit)));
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
