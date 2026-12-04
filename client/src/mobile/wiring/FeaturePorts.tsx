import type { ReactElement, ReactNode } from 'react';
import { useQueryClient } from '@tanstack/react-query';

import { AcquisitionProvider, type Acquisition } from '@features/download';
import { DetailProvider, UnreleasedSearchHits } from '@features/search';
import { DiscoveryProvider, type SearchStateStore } from '@features/search';
import { LibraryProvider, PlaylistsProvider } from '@features/library';
import { OfflineProvider, type Offline } from '@features/offline';
import { QueueProvider, type QueueStore } from '@features/playback';
import { SettingsProvider } from '@features/settings';
import { useSessionLifecycle } from '@shared/session';
import { useShowFailure } from '@shared/ui';

import { detailPlaylistSheet } from '@/mobile/bridges/searchToLibrary';
import { discoveryClearHistory } from '@/mobile/bridges/searchClearHistory';
import { detailAcquisition } from '@/mobile/bridges/searchToDownload';
import { libraryAcquisition } from '@/mobile/bridges/libraryToDownload';
import { libraryOffline } from '@/mobile/bridges/libraryToOffline';
import { libraryPlaylists } from '@/mobile/bridges/libraryPlaylists';
import { settingsDownloads } from '@/mobile/bridges/settingsToOffline';
import { settingsClearHistory } from '@/mobile/bridges/settingsToSearch';
import { useSettingsAccount } from '@/mobile/bridges/settingsToAccount';
import type { FeaturePortSet } from '@/mobile/wiring/httpFeaturePorts';

interface PortsProps {
  ports: FeaturePortSet;
  children: ReactNode;
}

interface FeaturePortsProps extends PortsProps {
  searchState: SearchStateStore;
  offline: Offline;
  acquisition: Acquisition;
  queueStore: QueueStore;
}

interface CatalogPortsProps extends PortsProps {
  offline: Offline;
  acquisition: Acquisition;
}

interface DiscoveryPortsProps extends PortsProps {
  searchState: SearchStateStore;
}

function DiscoveryPorts({ ports, searchState, children }: DiscoveryPortsProps): ReactElement {
  const queryClient = useQueryClient();
  const session = useSessionLifecycle();
  return (
    <DiscoveryProvider
      discover={ports.discover}
      favorites={ports.favorites}
      searchState={searchState}
      unreleasedHits={UnreleasedSearchHits}
      clearHistory={discoveryClearHistory(queryClient, ports.searchHistory, session)}
    >
      {children}
    </DiscoveryProvider>
  );
}

function CatalogPorts({ ports, offline, acquisition, children }: CatalogPortsProps): ReactElement {
  const session = useSessionLifecycle();
  const showFailure = useShowFailure();
  return (
    <DetailProvider
      port={ports.detail}
      playlistSheet={detailPlaylistSheet}
      acquisition={detailAcquisition(acquisition, ports.acquisition, session)}
    >
      <LibraryProvider
        port={ports.library}
        playlists={libraryPlaylists(ports.playlists, session, showFailure)}
        offline={libraryOffline(offline)}
        acquisition={libraryAcquisition(acquisition, ports.acquisition, session)}
      >
        {children}
      </LibraryProvider>
    </DetailProvider>
  );
}

function SharedPorts({ ports, children }: PortsProps): ReactElement {
  return <PlaylistsProvider port={ports.playlists}>{children}</PlaylistsProvider>;
}

export function FeaturePorts({
  ports,
  searchState,
  offline,
  acquisition,
  queueStore,
  children,
}: FeaturePortsProps): ReactElement {
  const queryClient = useQueryClient();
  const session = useSessionLifecycle();
  const settingsAccount = useSettingsAccount();
  return (
    <QueueProvider store={queueStore}>
      <OfflineProvider offline={offline}>
        <AcquisitionProvider acquisition={acquisition}>
          <SharedPorts ports={ports}>
            <SettingsProvider
              port={ports.settings}
              clearHistory={settingsClearHistory(queryClient, ports.searchHistory, session)}
              downloads={settingsDownloads(offline)}
              account={settingsAccount}
            >
              <CatalogPorts ports={ports} offline={offline} acquisition={acquisition}>
                <DiscoveryPorts ports={ports} searchState={searchState}>
                  {children}
                </DiscoveryPorts>
              </CatalogPorts>
            </SettingsProvider>
          </SharedPorts>
        </AcquisitionProvider>
      </OfflineProvider>
    </QueueProvider>
  );
}
