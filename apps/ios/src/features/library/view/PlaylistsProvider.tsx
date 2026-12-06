import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { PlaylistsPort } from '@features/library/ports/playlistsPorts';

const PlaylistsPortContext = createContext<PlaylistsPort | null>(null);

interface PlaylistsProviderProps {
  port: PlaylistsPort;
  children: ReactNode;
}

export function PlaylistsProvider({ port, children }: PlaylistsProviderProps): ReactElement {
  return <PlaylistsPortContext.Provider value={port}>{children}</PlaylistsPortContext.Provider>;
}

export function usePlaylistsPort(): PlaylistsPort {
  const port = use(PlaylistsPortContext);
  if (port === null) throw new Error('no playlists port provided: mount PlaylistsProvider');
  return port;
}
