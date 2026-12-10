import { QueryClientProvider } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { AuthProvider } from '@shared/auth';
import type { AuthSource } from '@shared/auth';
import { DevicePrefsProvider } from '@shared/devicePrefs';
import type { DevicePrefsStore } from '@shared/devicePrefs';
import { DownloadsProvider } from '@features/download';
import type { DownloadsService } from '@features/download';
import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import type { LibraryPorts } from '@features/library';
import { PlayerProvider } from '@features/playback';
import type { LyricsPort, Player } from '@features/playback';
import { SearchProvider } from '@features/search';
import type { SearchPorts } from '@features/search';
import { SettingsProvider } from '@features/settings';
import type { SettingsPorts } from '@features/settings';
import { AppRoutes } from '@/web/view/AppRoutes';

interface AppProps {
  source: AuthSource;
  queries: QueryClient;
  player: Player;
  lyrics: LyricsPort;
  downloads: DownloadsService;
  searchPorts: SearchPorts;
  libraryPorts: LibraryPorts;
  settingsPorts: SettingsPorts;
  prefs: DevicePrefsStore;
}

export function App({
  source,
  queries,
  player,
  lyrics,
  downloads,
  searchPorts,
  libraryPorts,
  settingsPorts,
  prefs,
}: AppProps) {
  return (
    <AuthProvider source={source}>
      <QueryClientProvider client={queries}>
        <DevicePrefsProvider store={prefs}>
          <PlayerProvider player={player} lyrics={lyrics}>
            <DownloadsProvider service={downloads}>
              <LibraryProvider ports={libraryPorts}>
                <SearchProvider ports={searchPorts} playlistSheet={AddToPlaylistSheet}>
                  <SettingsProvider ports={settingsPorts}>
                    <BrowserRouter>
                      <AppRoutes />
                    </BrowserRouter>
                  </SettingsProvider>
                </SearchProvider>
              </LibraryProvider>
            </DownloadsProvider>
          </PlayerProvider>
        </DevicePrefsProvider>
      </QueryClientProvider>
    </AuthProvider>
  );
}
