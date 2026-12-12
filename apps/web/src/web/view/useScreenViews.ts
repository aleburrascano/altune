import { PLAYER_OVERLAY_ROUTES } from '@features/playback';
import type { ScreenName } from '@shared/telemetry';
import { SCREEN_ROUTE_PATTERNS, screenOfRoute, useTelemetry } from '@shared/telemetry';
import { useEffect } from 'react';
import { matchPath, useLocation } from 'react-router-dom';

const UNKNOWN_SCREEN: ScreenName = 'not_found';

function screenOf(pathname: string): ScreenName | null {
  const found = SCREEN_ROUTE_PATTERNS.find((pattern) =>
    matchPath({ path: pattern, end: true }, pathname),
  );
  if (found !== undefined && PLAYER_OVERLAY_ROUTES.includes(found)) return null;
  return (found === undefined ? undefined : screenOfRoute(found)) ?? UNKNOWN_SCREEN;
}

export function useScreenViews(): void {
  const { pathname } = useLocation();
  const telemetry = useTelemetry();
  useEffect(() => {
    const screen = screenOf(pathname);
    if (screen !== null) telemetry.recordScreenView(screen);
  }, [pathname, telemetry]);
}
