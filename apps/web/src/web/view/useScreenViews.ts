import type { ScreenName } from '@shared/telemetry';
import { SCREEN_ROUTE_PATTERNS, screenOfRoute, useTelemetry } from '@shared/telemetry';
import { useEffect } from 'react';
import { matchPath, useLocation } from 'react-router-dom';

const UNKNOWN_SCREEN: ScreenName = 'not_found';

function screenOf(pathname: string): ScreenName {
  const found = SCREEN_ROUTE_PATTERNS.find((pattern) =>
    matchPath({ path: pattern, end: true }, pathname),
  );
  return (found === undefined ? undefined : screenOfRoute(found)) ?? UNKNOWN_SCREEN;
}

export function useScreenViews(): void {
  const { pathname } = useLocation();
  const telemetry = useTelemetry();
  useEffect(() => {
    telemetry.recordScreenView(screenOf(pathname));
  }, [pathname, telemetry]);
}
