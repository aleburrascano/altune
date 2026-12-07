import type { QueryClient } from '@tanstack/react-query';
import type { ApiClient, ApiFetch } from '@shared/apiClient';
import type { AuthSource } from '@shared/auth';
import { wallNow } from '@shared/timing';
import {
  createBrowserScheduler,
  createDownloadsService,
  createHttpAcquisitionPort,
  createHttpStreamOpener,
} from '@features/download';
import type { DownloadsService } from '@features/download';
import { accessTokenOf } from '@/web/wiring/client';

export function createAppDownloads(
  origin: string,
  client: ApiClient,
  source: AuthSource,
  fetch: ApiFetch,
  queries: QueryClient,
): DownloadsService {
  return createDownloadsService({
    opener: createHttpStreamOpener({
      url: `${origin}/v1/events`,
      fetch,
      accessToken: () => accessTokenOf(source),
    }),
    scheduler: createBrowserScheduler(),
    acquisition: createHttpAcquisitionPort(client),
    random: () => Math.random(),
    now: wallNow,
    onLibraryChanged: () => {
      void queries.invalidateQueries();
    },
  });
}
