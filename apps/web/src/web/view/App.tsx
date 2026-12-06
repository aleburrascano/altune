import { QueryClientProvider } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { AuthProvider } from '@shared/auth';
import type { AuthSource } from '@shared/auth';
import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import type { LibraryPorts } from '@features/library';
import { PlayerProvider } from '@features/playback';
import type { Player } from '@features/playback';
import { SearchProvider } from '@features/search';
import type { SearchPorts } from '@features/search';
import { AppRoutes } from '@/web/view/AppRoutes';

interface AppProps {
  source: AuthSource;
  queries: QueryClient;
  player: Player;
  searchPorts: SearchPorts;
  libraryPorts: LibraryPorts;
}

export function App({ source, queries, player, searchPorts, libraryPorts }: AppProps) {
  return (
    <AuthProvider source={source}>
      <QueryClientProvider client={queries}>
        <PlayerProvider player={player}>
          <LibraryProvider ports={libraryPorts}>
            <SearchProvider ports={searchPorts} playlistSheet={AddToPlaylistSheet}>
              <BrowserRouter>
                <AppRoutes />
              </BrowserRouter>
            </SearchProvider>
          </LibraryProvider>
        </PlayerProvider>
      </QueryClientProvider>
    </AuthProvider>
  );
}
