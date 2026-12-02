import type { QueryClient } from '@tanstack/react-query';

import { supabase, withinAuthDeadline } from '@shared/auth';
import { systemRandom } from '@shared/id';
import { isAppActive, subscribeAppState } from '@shared/lifecycle';
import { warn } from '@shared/log';
import { recordEvent } from '@shared/telemetry';

import type { EventEffects } from '@shared/events/core/serverEventTypes';
import type { ServerEvent } from '@shared/events/core/sseFrames';
import { openStreamRequest } from '@shared/events/adapters/http/streamRequest';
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

const streamIO: StreamIO = {
  openRequest: openStreamRequest,
  random: systemRandom,
  warn,
};

function createSSEClient(
  url: string,
  getToken: () => Promise<string | null>,
  onEvent: (event: ServerEvent) => void,
  onError: (error: unknown) => void,
): SSEClient {
  return new SSEClient(url, getToken, onEvent, onError, streamIO);
}

const foreground: AppForeground = { isActive: isAppActive, subscribe: subscribeAppState };

export function startAppServerEvents(cache: QueryClient, effects: EventEffects): () => void {
  return startServerEvents({
    cache,
    createClient: createSSEClient,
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
