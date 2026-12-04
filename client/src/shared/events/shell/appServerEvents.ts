import type { QueryClient } from '@tanstack/react-query';

import { openStreamRequest, type ApiClient } from '@shared/apiClient';
import { supabase, withinAuthDeadline } from '@shared/auth';
import { systemRandom } from '@shared/id';
import { isAppActive, subscribeAppState } from '@shared/lifecycle';
import { warn } from '@shared/log';
import { recordEvent } from '@shared/telemetry';

import type { EventEffects } from '@shared/events/core/serverEventTypes';
import { SSEClient } from '@shared/events/shell/sseClient';
import type { StreamIO } from '@shared/events/shell/sseClient';
import { startServerEvents } from '@shared/events/shell/startServerEvents';
import type { AppForeground } from '@shared/events/shell/startServerEvents';

async function getAccessToken(): Promise<string | null> {
  const { data: stored } = await withinAuthDeadline(
    supabase.auth.getSession(),
    'event stream auth lookup',
  );
  return stored.session?.access_token ?? null;
}

function createStreamIO(api: Pick<ApiClient, 'newCorrelationId'>): StreamIO {
  return {
    openRequest: openStreamRequest,
    random: systemRandom,
    newCorrelationId: () => api.newCorrelationId(),
    warn,
  };
}

const foreground: AppForeground = { isActive: isAppActive, subscribe: subscribeAppState };

export function startAppServerEvents(
  cache: QueryClient,
  effects: EventEffects,
  api: Pick<ApiClient, 'newCorrelationId' | 'url'>,
): () => void {
  const streamIO = createStreamIO(api);
  return startServerEvents({
    cache,
    eventsUrl: api.url('/v1/events'),
    createClient: (url, getToken, onEvent, onError) =>
      new SSEClient(url, getToken, onEvent, onError, streamIO),
    getToken: getAccessToken,
    foreground,
    warn,
    effects,
  });
}

export function sendScreenView(route: string): void {
  recordEvent({ type: 'screen_view', payload: { route } }).catch((error: unknown) => {
    warn('[telemetry] recording event failed', error);
  });
}
