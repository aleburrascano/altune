import { useTelemetry } from '@shared/telemetry';
import { createShowFailure, type ShowFailureAlert } from '@shared/ui/core/failure/showFailure';
import { useDialogs } from '@shared/ui/view/dialog/DialogsProvider';

export function useShowFailure(): ShowFailureAlert {
  const telemetry = useTelemetry();
  const dialogs = useDialogs();
  return createShowFailure({ telemetry, dialogs });
}
