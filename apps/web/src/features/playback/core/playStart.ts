import type { PlayStartPayload } from '@features/playback/ports/playbackPorts';
import { optionalId } from '@generated/events.generated';

export type PlayTrigger = 'play' | 'queue' | 'resume' | 'remote';

export interface PlayMarks {
  readonly requestedAt: number;
  readonly firstSinceLaunch: boolean;
  readonly sinceLaunchMs: number;
  readonly sessionRenewing: boolean;
  urlsAt: number | null;
  readyAt: number | null;
  cacheHit: boolean;
  urlPrefetched: boolean;
}

const AUDIO_ROUTE_UNKNOWN = 'unknown';

export function sinceMs(from: number, to: number): number {
  return Math.max(0, Math.round(to - from));
}

function afterRequest(marks: PlayMarks, at: number | null): number | undefined {
  return at === null ? undefined : sinceMs(marks.requestedAt, at);
}

export function stepPayload(marks: PlayMarks, now: number): PlayStartPayload {
  return {
    start_ms: sinceMs(marks.requestedAt, now),
    urls_ms: afterRequest(marks, marks.urlsAt),
    ready_ms: afterRequest(marks, marks.readyAt),
    prefetched: marks.urlPrefetched,
    local: marks.cacheHit,
    cache_hit: marks.cacheHit,
    url_prefetched: marks.urlPrefetched,
    acquired: false,
    first_play_since_launch: marks.firstSinceLaunch,
    since_launch_ms: marks.sinceLaunchMs,
    session_restoring: marks.sessionRenewing,
    setup_needed: false,
    route: optionalId('route', AUDIO_ROUTE_UNKNOWN),
  };
}
