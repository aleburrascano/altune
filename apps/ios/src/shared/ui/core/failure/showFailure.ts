import type { TrackId } from '@shared/catalog';
import type { Telemetry } from '@shared/telemetry';
import type { Dialogs } from '@shared/ui/ports/dialogs';

const MAX_MESSAGE_LENGTH = 200;

export interface FailureAlert {
  surface: string;
  title: string;
  message: string;
  trackId?: TrackId;
}

export type ShowFailureAlert = (alert: FailureAlert) => void;

interface ShowFailureDeps {
  telemetry: Pick<Telemetry, 'recordFailureShown'>;
  dialogs: Pick<Dialogs, 'alert'>;
}

export function createShowFailure({ telemetry, dialogs }: ShowFailureDeps): ShowFailureAlert {
  return ({ surface, title, message, trackId }) => {
    telemetry.recordFailureShown({
      surface,
      message: message.slice(0, MAX_MESSAGE_LENGTH),
      ...(trackId === undefined ? undefined : { track_id: trackId }),
    });
    dialogs.alert(title, message);
  };
}
