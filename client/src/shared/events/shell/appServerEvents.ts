import type { QueryClient } from '@tanstack/react-query';

import { openStreamRequest, type ApiAuth, type ApiClient } from '@shared/apiClient';
import { withinAuthDeadline, type SessionExpiry } from '@shared/auth';
import type { SessionLifecycle } from '@shared/session';
import { systemRandom } from '@shared/id';
import type { AppStateHub } from '@shared/lifecycle';
import { warn } from '@shared/log';
import type { Telemetry } from '@shared/telemetry';

import type { EventEffects } from '@shared/events/core/serverEventTypes';
import { SSEClient } from '@shared/events/shell/sseClient';
import type { StreamIO } from '@shared/events/shell/sseClient';
import { startServerEvents } from '@shared/events/shell/startServerEvents';
import type { TrackCache } from '@shared/events/shell/trackCachePatch';

export interface AppServerEventsServices {
  readonly appState: AppStateHub;
  readonly trackCache: TrackCache;
  readonly auth: ApiAuth;
  readonly expiry: SessionExpiry;
  readonly session: Pick<SessionLifecycle, 'onSignOut'>;
  readonly telemetry: Pick<Telemetry, 'recordEvent'>;
}

async function getAccessToken(auth: ApiAuth): Promise<string | null> {
  const { data: stored } = await withinAuthDeadline(auth.getSession(), 'event stream auth lookup');
  return stored.session?.access_token ?? null;
}

function createStreamIO(
  api: Pick<ApiClient, 'newCorrelationId'>,
  expiry: SessionExpiry,
  telemetry: Pick<Telemetry, 'recordEvent'>,
): StreamIO {
  return {
    openRequest: openStreamRequest,
    random: systemRandom,
    newCorrelationId: () => api.newCorrelationId(),
    expiry,
    warn,
    recordEvent: (event) => telemetry.recordEvent(event),
  };
}

export function startAppServerEvents(
  cache: QueryClient,
  effects: EventEffects,
  api: Pick<ApiClient, 'newCorrelationId' | 'url'>,
  { appState, auth, expiry, session, telemetry, trackCache }: AppServerEventsServices,
): () => void {
  const streamIO = createStreamIO(api, expiry, telemetry);
  return startServerEvents({
    cache,
    eventsUrl: api.url('/v1/events'),
    createClient: (url, getToken, onEvent, onError) =>
      new SSEClient(url, getToken, onEvent, onError, streamIO),
    getToken: () => getAccessToken(auth),
    foreground: appState,
    onSignOut: session.onSignOut,
    warn,
    effects,
    trackCache,
  });
}

export function sendScreenView(
  { recordEvent }: Pick<Telemetry, 'recordEvent'>,
  route: string,
): void {
  recordEvent({ type: 'screen_view', payload: { route } }).catch((error: unknown) => {
    warn('[telemetry] recording event failed', error);
  });
}
