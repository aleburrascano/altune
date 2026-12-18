import type { Hit } from '@features/search/core/hit';
import type { NewTrack } from '@features/search/core/newTrack';
import { usePerformAction } from '@shared/actions';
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
import { useEffect, useRef } from 'react';

export interface SaveJourneys {
  readonly beginRetry: (ownedTrackId: string) => void;
  readonly beginAdd: (key: string) => void;
  readonly requested: (hit: Hit, track: NewTrack, savedId: string) => void;
  readonly answered: (key: string, error: unknown) => void;
  readonly shown: (key: string, savedId: string | undefined, error: unknown) => void;
}

function createdKey(key: string): string {
  return `${key}#created`;
}

export function useSaveJourneys(searchId: string | null, busy: readonly string[]): SaveJourneys {
  const telemetry = useTelemetry();
  const perform = usePerformAction();
  const rendered = useRef(new Map<string, () => void>());

  useEffect(() => {
    for (const key of busy) {
      rendered.current.get(key)?.();
      rendered.current.delete(key);
    }
  }, [busy]);

  return {
    beginRetry: (ownedTrackId) => {
      perform(
        'acquisition.track.retry',
        holdStarted(telemetry, beginRetryTapped(telemetry.journeyEnv), ownedTrackId),
      );
    },
    beginAdd: (key) => {
      const added =
        searchId === null
          ? beginAddTapped(telemetry.journeyEnv)
          : beginAddTapped(telemetry.journeyEnv, searchId);
      holdCopy(telemetry, added, createdKey(key));
      const busyShown = new Promise<void>((resolve) => {
        rendered.current.set(key, resolve);
      });
      timeUntil(added.journey, 'tap_to_state_ms', busyShown);
      perform('discover.result.add', holdStarted(telemetry, added, key));
    },
    requested: (hit, track, savedId) => {
      telemetry.record(holdSaveRequested(telemetry, savedId));
      telemetry.record(
        libraryAddEvent(searchId, {
          provider: hit.sources[0]?.provider ?? null,
          externalId: hit.sources[0]?.externalId ?? null,
          year: track.year,
          resultSignature: hit.resultSignature,
        }),
      );
    },
    answered: (key, error) => {
      const created = telemetry.journeys.take('add_tapped', createdKey(key));
      if (created === undefined) return;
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
    },
    shown: (key, savedId, error) => {
      const tapped = telemetry.journeys.take('add_tapped', key);
      if (tapped !== undefined && error === null) recordEnded(telemetry, endRowShowsAdded(tapped));
      const row =
        savedId === undefined || error !== null
          ? undefined
          : telemetry.journeys.take('track_save_requested', saveSubject(savedId, 'row'));
      if (row !== undefined) recordEnded(telemetry, endTrackRowShown(row));
    },
  };
}
