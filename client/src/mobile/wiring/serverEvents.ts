import { useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';

import type { ApiAuth, ApiClient } from '@shared/apiClient';
import { useAuthServices, useSession } from '@shared/auth';
import { useSessionLifecycle } from '@shared/session';
import {
  sendScreenView,
  startAppServerEvents,
  useScreenViews,
  useTrackCache,
} from '@shared/events';
import { useAppStateHub } from '@shared/lifecycle';
import { useRouteSegments } from '@shared/navigation';
import { useTelemetry } from '@shared/telemetry';
import { useAcquisition } from '@features/download';
import { useOffline } from '@features/offline';
import { acquisitionEffects } from '@/mobile/bridges/eventsToDownload';
import { eventEffects } from '@/mobile/bridges/eventsToOffline';
import { screenViewRoute } from '@/mobile/wiring/screenViewRoute';

interface ServerEventsBridgeProps {
  api: Pick<ApiClient, 'newCorrelationId' | 'url'>;
  auth: ApiAuth;
}

export function ServerEventsBridge({ api, auth }: ServerEventsBridgeProps): null {
  const queryClient = useQueryClient();
  const offline = useOffline();
  const acquisition = useAcquisition();
  const session = useSessionLifecycle();
  const { expiry } = useAuthServices();
  const telemetry = useTelemetry();
  const appState = useAppStateHub();
  const trackCache = useTrackCache();
  useEffect(
    () =>
      startAppServerEvents(
        queryClient,
        {
          ...acquisitionEffects(acquisition),
          ...eventEffects(offline),
        },
        api,
        { appState, auth, expiry, session, telemetry, trackCache },
      ),
    [
      queryClient,
      offline,
      acquisition,
      api,
      appState,
      auth,
      expiry,
      session,
      telemetry,
      trackCache,
    ],
  );
  return null;
}

export function ScreenViewsBridge(): null {
  const route = screenViewRoute(useRouteSegments());
  const { status } = useSession();
  const telemetry = useTelemetry();
  useScreenViews(route, status === 'signed-in' ? 'signed-in' : 'signed-out', (viewedRoute) =>
    sendScreenView(telemetry, viewedRoute),
  );
  return null;
}
