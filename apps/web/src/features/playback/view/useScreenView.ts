import type { ScreenName } from '@shared/telemetry';
import { useTelemetry } from '@shared/telemetry';
import { useEffect } from 'react';

export function useScreenView(screen: ScreenName | null): void {
  const telemetry = useTelemetry();
  useEffect(() => {
    if (screen !== null) telemetry.recordScreenView(screen);
  }, [telemetry, screen]);
}
