import { useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';

import type { ApiAuth, ApiClient } from '@shared/apiClient';
import { useAuthServices, useSession } from '@shared/auth';
import { useSessionLifecycle } from '@shared/session';
import { sendScreenView, startAppServerEvents, useScreenViews } from '@shared/events';
import { useRouteSegments } from '@shared/navigation';
import { useAcquisition } from '@features/acquisition';
import { useOffline } from '@features/offline';
import { acquisitionEffects } from '@/mobile/bridges/eventsToAcquisition';
import { eventEffects } from '@/mobile/bridges/eventsToOffline';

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
  useEffect(
    () =>
      startAppServerEvents(
        queryClient,
        {
          ...acquisitionEffects(acquisition),
          ...eventEffects(offline),
        },
        api,
        { auth, expiry, session },
      ),
    [queryClient, offline, acquisition, api, auth, expiry, session],
  );
  return null;
}

export function ScreenViewsBridge(): null {
  const route = '/' + useRouteSegments().join('/');
  const { status } = useSession();
  useScreenViews(route, status === 'signed-in' ? 'signed-in' : 'signed-out', sendScreenView);
  return null;
}
