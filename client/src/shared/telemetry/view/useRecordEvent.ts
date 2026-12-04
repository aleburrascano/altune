import { useMutation } from '@tanstack/react-query';

import { warn } from '@shared/log';
import { useTelemetry } from '@shared/telemetry/view/TelemetryProvider';

export function useRecordEvent() {
  const { recordEvent } = useTelemetry();
  return useMutation({
    mutationFn: recordEvent,
    onError: (error) => {
      warn('[discovery] event tracking failed', error);
    },
  });
}
