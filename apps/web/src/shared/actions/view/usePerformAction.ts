import type { ActionName, BuiltEvent } from '@shared/telemetry';
import { buildActionPerformed, useTelemetry } from '@shared/telemetry';
import { useCallback } from 'react';

export type PerformAction = (action: ActionName, ownEvent?: BuiltEvent) => void;

export function usePerformAction(): PerformAction {
  const telemetry = useTelemetry();
  return useCallback(
    (action, ownEvent) => {
      telemetry.record(ownEvent ?? buildActionPerformed({ action }));
    },
    [telemetry],
  );
}
