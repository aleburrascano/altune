import type { TrackId } from '@shared/catalog';
import { recordFailureShown } from '@shared/telemetry';
import { showAlert } from '@shared/ui/shell/dialogs';

const MAX_MESSAGE_LENGTH = 200;

export interface FailureAlert {
  surface: string;
  title: string;
  message: string;
  trackId?: TrackId;
}

export function showFailureAlert({ surface, title, message, trackId }: FailureAlert): void {
  recordFailureShown({
    surface,
    message: message.slice(0, MAX_MESSAGE_LENGTH),
    ...(trackId === undefined ? {} : { track_id: trackId }),
  });
  showAlert(title, message);
}
