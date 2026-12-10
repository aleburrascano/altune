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
import { TelemetryProvider } from '@shared/telemetry';
import type { Telemetry } from '@shared/telemetry';
import { ErrorBoundary } from '@/web/view/ErrorBoundary';
import { AppRoutes } from '@/web/view/Routes';

interface AppProps {
  telemetry: Telemetry;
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
  telemetry,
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
    <TelemetryProvider telemetry={telemetry}>
      <AuthProvider source={source}>
        <QueryClientProvider client={queries}>
          <DevicePrefsProvider store={prefs}>
            <PlayerProvider player={player} lyrics={lyrics}>
              <DownloadsProvider service={downloads}>
                <LibraryProvider ports={libraryPorts}>
                  <SearchProvider ports={searchPorts} playlistSheet={AddToPlaylistSheet}>
                    <SettingsProvider ports={settingsPorts}>
                      <BrowserRouter>
                        <ErrorBoundary>
                          <AppRoutes />
                        </ErrorBoundary>
                      </BrowserRouter>
                    </SettingsProvider>
                  </SearchProvider>
                </LibraryProvider>
              </DownloadsProvider>
            </PlayerProvider>
          </DevicePrefsProvider>
        </QueryClientProvider>
      </AuthProvider>
    </TelemetryProvider>
  );
}
