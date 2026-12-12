import type { DownloadsService } from '@features/download';
import {
  createBrowserScheduler,
  createDownloadsService,
  createHttpAcquisitionPort,
  createHttpStreamOpener,
} from '@features/download';
import type { ApiClient, ApiFetch } from '@shared/apiClient';
import type { AuthSource } from '@shared/auth';
import type { Telemetry } from '@shared/telemetry';
import { wallNow } from '@shared/timing';
import type { QueryClient } from '@tanstack/react-query';
import { accessTokenOf } from '@/web/wiring/client';

interface AppDownloadsDeps {
  readonly origin: string;
  readonly client: ApiClient;
  readonly source: AuthSource;
  readonly fetch: ApiFetch;
  readonly queries: QueryClient;
  readonly telemetry: Telemetry;
}

export function createAppDownloads({
  origin,
  client,
  source,
  fetch,
  queries,
  telemetry,
}: AppDownloadsDeps): DownloadsService {
  return createDownloadsService({
    opener: createHttpStreamOpener({
      origin,
      fetch,
      accessToken: () => accessTokenOf(source),
    }),
    scheduler: createBrowserScheduler(),
    acquisition: createHttpAcquisitionPort(client),
    telemetry,
    random: () => Math.random(),
    now: wallNow,
    onLibraryChanged: () => {
      void queries.invalidateQueries();
    },
  });
}
