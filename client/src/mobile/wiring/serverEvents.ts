import { useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';

import { useSession } from '@shared/auth';
import { sendScreenView, startAppServerEvents, useScreenViews } from '@shared/events';
import { useRouteSegments } from '@shared/navigation';
import { useAcquisition } from '@features/acquisition';
import { useOffline } from '@features/offline';
import { acquisitionEffects } from '@/mobile/bridges/eventsToAcquisition';
import { eventEffects } from '@/mobile/bridges/eventsToOffline';

export function ServerEventsBridge(): null {
  const queryClient = useQueryClient();
  const offline = useOffline();
  const acquisition = useAcquisition();
  useEffect(
    () =>
      startAppServerEvents(queryClient, {
        ...acquisitionEffects(acquisition),
        ...eventEffects(offline),
      }),
    [queryClient, offline, acquisition],
  );
  return null;
}

export function ScreenViewsBridge(): null {
  const route = '/' + useRouteSegments().join('/');
  const { status } = useSession();
  useScreenViews(route, status === 'signed-in' ? 'signed-in' : 'signed-out', sendScreenView);
  return null;
}
