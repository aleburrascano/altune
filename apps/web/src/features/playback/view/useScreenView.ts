import type { ScreenName } from '@shared/telemetry';
import { useTelemetry } from '@shared/telemetry';
import { useEffect } from 'react';

export function useScreenView(screen: ScreenName): void {
  const telemetry = useTelemetry();
  useEffect(() => {
    telemetry.recordScreenView(screen);
  }, [telemetry, screen]);
}
