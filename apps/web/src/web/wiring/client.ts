import type { ApiClient, ApiFetch } from '@shared/apiClient';
import { createApiClient } from '@shared/apiClient';
import type { AuthSource } from '@shared/auth';
import { createLocalPrefsStorage } from '@shared/devicePrefs';
import { warn } from '@shared/log';
import type { Telemetry } from '@shared/telemetry';
import {
  createBrowserScheduler,
  createHttpEventSender,
  createOutboxStorage,
  createPageLifecycle,
  createTelemetry,
} from '@shared/telemetry';
import { monotonicNow, wallNow } from '@shared/timing';
import { APP_VERSION } from '@/web/wiring/buildVersion';

export async function accessTokenOf(source: AuthSource): Promise<string | null> {
  const { session } = await source.getSession();
  return session?.access_token ?? null;
}

export function createClient(origin: string, source: AuthSource, fetch: ApiFetch): ApiClient {
  return createApiClient(
    { baseUrl: origin },
    {
      fetch,
      accessToken: () => accessTokenOf(source),
      newCorrelationId: () => crypto.randomUUID(),
    },
  );
}

export function createClientTelemetry(
  origin: string,
  source: AuthSource,
  fetch: ApiFetch,
  page: Pick<Window, 'addEventListener' | 'removeEventListener' | 'document'>,
): Telemetry {
  const log = { warn };
  return createTelemetry({
    clock: {
      now: wallNow,
      monotonicNow,
      random: () => Math.random(),
      newId: () => crypto.randomUUID(),
    },
    scheduler: createBrowserScheduler(),
    sender: createHttpEventSender({
      origin,
      fetch,
      accessToken: () => accessTokenOf(source),
      appVersion: APP_VERSION,
    }),
    store: createOutboxStorage(createLocalPrefsStorage(), log),
    lifecycle: createPageLifecycle({ document: page.document, window: page }),
    log,
    appVersion: APP_VERSION,
  });
}
