import type { DownloadsService } from '@features/download';
import {
  createBrowserScheduler,
  createDownloadsService,
  createHttpAcquisitionPort,
  createHttpStreamOpener,
} from '@features/download';
import { createHttpPlaylistsPort, createPlaylistEvents } from '@features/library';
import type { ApiClient } from '@shared/apiClient';
import { warn } from '@shared/log';
import type { Telemetry } from '@shared/telemetry';
import { wallNow } from '@shared/timing';
import type { QueryClient } from '@tanstack/react-query';

interface AppDownloadsDeps {
  readonly client: ApiClient;
  readonly queries: QueryClient;
  readonly telemetry: Telemetry;
}

export function createAppDownloads({
  client,
  queries,
  telemetry,
}: AppDownloadsDeps): DownloadsService {
  const playlistEvents = createPlaylistEvents({
    queries,
    playlists: createHttpPlaylistsPort(client),
  });
  const log = { warn };
  return createDownloadsService({
    opener: createHttpStreamOpener({ client, log, now: wallNow }),
    scheduler: createBrowserScheduler(),
    now: wallNow,
    acquisition: createHttpAcquisitionPort({ client, log }),
    telemetry,
    log,
    random: () => Math.random(),
    onLibraryFrame: (frame) => playlistEvents.handle(frame),
    onLibraryChanged: () => {
      void queries.invalidateQueries();
    },
  });
}
