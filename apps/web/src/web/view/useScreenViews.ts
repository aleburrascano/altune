import { useEffect } from 'react';
import { matchPath, useLocation } from 'react-router-dom';
import { LIBRARY_PATH, LIBRARY_ROUTE_PATTERNS } from '@features/library';
import { SEARCH_PATH, SEARCH_ROUTE_PATTERNS } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { useTelemetry } from '@shared/telemetry';

const HOME_PATH = '/';
const UNKNOWN_ROUTE = '*';

const FRAME_ROUTES: readonly string[] = [
  HOME_PATH,
  SEARCH_PATH,
  ...Object.values(SEARCH_ROUTE_PATTERNS),
  LIBRARY_PATH,
  ...Object.values(LIBRARY_ROUTE_PATTERNS),
  SETTINGS_PATH,
];

function routePatternOf(pathname: string): string {
  const found = FRAME_ROUTES.find((pattern) => matchPath({ path: pattern, end: true }, pathname));
  return found ?? UNKNOWN_ROUTE;
}

export function useScreenViews(): void {
  const { pathname } = useLocation();
  const telemetry = useTelemetry();
  useEffect(() => {
    telemetry.recordScreenView(routePatternOf(pathname));
  }, [pathname, telemetry]);
}
