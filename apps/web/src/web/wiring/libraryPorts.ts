import type { ApiClient } from '@shared/apiClient';
import { createHttpLibraryPort, createHttpPlaylistsPort } from '@features/library';
import type { LibraryPorts } from '@features/library';
import { createPlayerComingPort } from '@features/search';

export function createLibraryPorts(client: ApiClient): LibraryPorts {
  return {
    library: createHttpLibraryPort(client),
    playlists: createHttpPlaylistsPort(client),
    playback: createPlayerComingPort(),
    newKey: () => crypto.randomUUID(),
  };
}
