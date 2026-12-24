import { attemptOf } from '@features/download/core/attempt';
import { errorReasonOf } from '@features/download/core/errorReason';
import type { ListedTrack } from '@features/download/core/lifecycle';
import { phaseOfStage } from '@features/download/core/phase';
import { refusalName, refusalOf } from '@features/download/core/retry';
import type { AcquisitionFacts, TrackStatusReport } from '@features/download/core/statusReport';
import type { AcquisitionPort, DownloadLog } from '@features/download/ports/downloadPorts';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import {
  fieldsOf,
  flagOf,
  listOf,
  numberOrNull,
  route,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { ApiError, failureKindOf, NetworkFailure } from '@shared/failure';

type KnownStatus = components['schemas']['AcquisitionStatusName'];

const STATUSES: readonly KnownStatus[] = ['pending', 'ready', 'failed'];
const REMEMBERED_UNKNOWN_STATUSES = 16;
const MISSING: TrackStatusReport = { status: 'missing' };

function parseFacts(value: unknown): AcquisitionFacts | null {
  if (value === undefined || value === null) return null;
  const at = 'status.server_facts';
  const fields = fieldsOf(value, at);
  function ms(key: string): number | null {
    return numberOrNull(fields[key], `${at}.${key}`);
  }
  return {
    queueWaitMs: ms('queue_wait_ms'),
    searchMs: ms('search_ms'),
    selectMs: ms('select_ms'),
    downloadMs: ms('download_ms'),
    verifyMs: ms('verify_ms'),
    tagMs: ms('tag_ms'),
    storeMs: ms('store_ms'),
    updateTrackMs: ms('update_track_ms'),
  };
}

function parseReport(body: unknown, whenUnknown: (status: unknown) => void): TrackStatusReport {
  const fields = fieldsOf(body, 'status');
  const status = STATUSES.find((known) => known === fields.acquisition_status);
  switch (status) {
    case undefined:
      whenUnknown(fields.acquisition_status);
      return { status: 'unknown' };
    case 'pending':
      return { status };
    case 'ready':
      if (fields.is_running === true) return { status: 'replacing' };
      return { status, attempt: attemptOf(fields.attempt), facts: parseFacts(fields.server_facts) };
    case 'failed':
      return {
        status,
        attempt: attemptOf(fields.attempt),
        reason: errorReasonOf(textOrNull(fields.failure_reason, 'status.failure_reason')),
        facts: parseFacts(fields.server_facts),
      };
  }
}

function parseRunning(item: unknown, at: string): ListedTrack {
  const fields = fieldsOf(item, at);
  return {
    trackId: textOf(fields.track_id, `${at}.track_id`),
    phase: phaseOfStage(fields.stage) ?? 'finding',
    names: {
      title: textOf(fields.title, `${at}.title`),
      artist: textOf(fields.artist, `${at}.artist`),
    },
  };
}

interface AcquisitionHttpConfig {
  readonly client: ApiClient;
  readonly log: DownloadLog;
}

export function createHttpAcquisitionPort({ client, log }: AcquisitionHttpConfig): AcquisitionPort {
  const unknownStatuses = new Set<unknown>();

  function warnOfUnknown(trackId: string, status: unknown): void {
    if (unknownStatuses.has(status)) return;
    const [oldest] = unknownStatuses;
    if (unknownStatuses.size === REMEMBERED_UNKNOWN_STATUSES) unknownStatuses.delete(oldest);
    unknownStatuses.add(status);
    log.warn(`[download] track ${trackId} has a status this app does not know`, status);
  }

  return {
    retry: async (trackId, isOver) => {
      try {
        await client.send('POST', route('/v1/tracks/{trackId}/retry', { trackId }));
        return { kind: 'started' };
      } catch (error) {
        if (!(error instanceof ApiError || error instanceof NetworkFailure)) throw error;
        const refusal = refusalOf(error);
        if (!isOver())
          log.warn(
            `[download] the retry of track ${trackId} was refused (${refusalName(refusal)})`,
            error,
          );
        return { kind: 'refused', refusal };
      }
    },
    status: async (trackId, isOver) => {
      try {
        const body = await client.get(route('/v1/tracks/{trackId}/status', { trackId }), {});
        return parseReport(body, (status) => {
          if (!isOver()) warnOfUnknown(trackId, status);
        });
      } catch (error) {
        if (failureKindOf(error) === 'not-found') return MISSING;
        throw error;
      }
    },
    running: async () => {
      const body = await client.get(route('/v1/downloads'), {});
      const fields = fieldsOf(body, 'downloads');
      return {
        tracks: listOf(fields.items, 'downloads.items', parseRunning),
        hasMore: flagOf(fields.has_more, 'downloads.has_more'),
        total: numberOrNull(fields.total, 'downloads.total'),
      };
    },
  };
}
