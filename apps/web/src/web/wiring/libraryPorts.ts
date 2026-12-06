import type { ApiClient } from '@shared/apiClient';
import { createHttpLibraryPort, createHttpPlaylistsPort } from '@features/library';
import type { LibraryPorts } from '@features/library';
import type { Player } from '@features/playback';
import { createLibraryPlayback } from '@/web/wiring/playbackPorts';

export function createLibraryPorts(client: ApiClient, player: Player): LibraryPorts {
  return {
    library: createHttpLibraryPort(client),
    playlists: createHttpPlaylistsPort(client),
    playback: createLibraryPlayback(player),
    newKey: () => crypto.randomUUID(),
  };
}
