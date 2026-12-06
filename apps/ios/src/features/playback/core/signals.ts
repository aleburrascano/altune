import type { PlaybackTrack } from '@shared/catalog';
import type { JsonObject } from '@shared/files';
import type { QueueSource } from '@features/playback/core/queueTypes';
import { libraryTrackId } from '@features/playback/core/playerStatus';

const LISTEN_THRESHOLD_MS = 30000;
const LISTEN_THRESHOLD_FRACTION_OF_TRACK = 0.5;

function listenThresholdMs(durationMs: number): number {
  if (durationMs > 0)
    return Math.min(LISTEN_THRESHOLD_MS, durationMs * LISTEN_THRESHOLD_FRACTION_OF_TRACK);
  return LISTEN_THRESHOLD_MS;
}

export function hasCrossedListenThreshold(positionMs: number, durationMs: number): boolean {
  return positionMs >= listenThresholdMs(durationMs);
}

export function buildTrackPayload(
  track: PlaybackTrack,
  queueSource: QueueSource | null,
  dwellMs?: number,
): JsonObject {
  return {
    title: track.title,
    artist: track.artist,
    source_kind: track.source.kind,
    track_id: libraryTrackId(track) ?? null,
    surface: queueSource?.kind ?? null,
    ...(track.resultSignature != null && { result_signature: track.resultSignature }),
    ...(dwellMs !== undefined && { dwell_ms: Math.round(dwellMs) }),
  };
}
