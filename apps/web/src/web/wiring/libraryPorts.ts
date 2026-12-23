import type { DownloadsService } from '@features/download';
import type { LibraryPorts } from '@features/library';
import { createHttpLibraryPort, createHttpPlaylistsPort } from '@features/library';
import type { Player } from '@features/playback';
import type { ApiClient } from '@shared/apiClient';
import { createRetryPort } from '@/web/wiring/downloadPorts';
import { createLibraryPlayback } from '@/web/wiring/playbackPorts';

export function createLibraryPorts(
  client: ApiClient,
  player: Player,
  downloads: DownloadsService,
): LibraryPorts {
  return {
    library: createHttpLibraryPort(client),
    downloads: createRetryPort(downloads),
    playlists: createHttpPlaylistsPort(client),
    playback: createLibraryPlayback(player),
    newKey: () => crypto.randomUUID(),
  };
}
