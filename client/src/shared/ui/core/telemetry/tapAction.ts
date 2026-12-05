import type { TrackId } from '@shared/catalog';
import type { UserActionPayload } from '@shared/telemetry';

export function tapAction(action: string, trackId: TrackId | undefined): UserActionPayload {
  return {
    action,
    outcome: 'tapped',
    ...(trackId === undefined ? undefined : { track_id: trackId }),
  };
}
