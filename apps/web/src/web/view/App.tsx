import type { AccountFlows } from '@features/account';
import { AccountProvider } from '@features/account';
import type { DownloadsService } from '@features/download';
import { DownloadsProvider } from '@features/download';
import type { LibraryPorts } from '@features/library';
import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import type { LyricsPort, Player } from '@features/playback';
import { PlayerProvider } from '@features/playback';
import type { SearchPorts } from '@features/search';
import { SearchProvider } from '@features/search';
import type { SettingsPorts } from '@features/settings';
import { SettingsProvider } from '@features/settings';
import type { AuthSource } from '@shared/auth';
import { AuthProvider } from '@shared/auth';
import type { DevicePrefsStore } from '@shared/devicePrefs';
import { DevicePrefsProvider } from '@shared/devicePrefs';
import type { Telemetry } from '@shared/telemetry';
import { TelemetryProvider } from '@shared/telemetry';
import type { QueryClient } from '@tanstack/react-query';
import { QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { ErrorBoundary } from '@/web/view/ErrorBoundary';
import type { LaunchSignals } from '@/web/view/LifecycleContext';
import { LaunchProvider } from '@/web/view/LifecycleContext';
import { AppRoutes } from '@/web/view/Routes';

interface AppProps {
  telemetry: Telemetry;
  source: AuthSource;
  account: AccountFlows;
  queries: QueryClient;
  player: Player;
  lyrics: LyricsPort;
  downloads: DownloadsService;
  searchPorts: SearchPorts;
  libraryPorts: LibraryPorts;
  settingsPorts: SettingsPorts;
  prefs: DevicePrefsStore;
  launch: LaunchSignals;
}

export function App({
  telemetry,
  source,
  account,
  queries,
  player,
  lyrics,
  downloads,
  searchPorts,
  libraryPorts,
  settingsPorts,
  prefs,
  launch,
}: AppProps) {
  return (
    <TelemetryProvider telemetry={telemetry}>
      <AuthProvider source={source}>
        <AccountProvider flows={account}>
          <QueryClientProvider client={queries}>
            <DevicePrefsProvider store={prefs}>
              <PlayerProvider player={player} lyrics={lyrics}>
                <DownloadsProvider service={downloads}>
                  <LibraryProvider ports={libraryPorts}>
                    <SearchProvider ports={searchPorts} playlistSheet={AddToPlaylistSheet}>
                      <SettingsProvider ports={settingsPorts}>
                        <BrowserRouter>
                          <LaunchProvider signals={launch}>
                            <ErrorBoundary>
                              <AppRoutes />
                            </ErrorBoundary>
                          </LaunchProvider>
                        </BrowserRouter>
                      </SettingsProvider>
                    </SearchProvider>
                  </LibraryProvider>
                </DownloadsProvider>
              </PlayerProvider>
            </DevicePrefsProvider>
          </QueryClientProvider>
        </AccountProvider>
      </AuthProvider>
    </TelemetryProvider>
  );
}
