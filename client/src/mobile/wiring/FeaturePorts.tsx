import { useMemo, type ReactElement, type ReactNode } from 'react';

import { AcquisitionProvider, type Acquisition } from '@features/acquisition';
import { DetailProvider, UnreleasedSearchHits } from '@features/detail';
import { DiscoveryProvider, type SearchStateStore } from '@features/discovery';
import { LibraryProvider } from '@features/library';
import { OfflineProvider, type Offline } from '@features/offline';
import { PlaylistsProvider } from '@features/playlists';
import { SearchHistoryProvider } from '@features/searchHistory';
import { SettingsProvider } from '@features/settings';

import { detailPlaylistSheet } from '@/mobile/wiring/bridges/detailToPlaylists';
import { useDiscoveryClearHistory } from '@/mobile/wiring/bridges/discoveryToSearchHistory';
import { detailAcquisition } from '@/mobile/wiring/bridges/detailToAcquisition';
import { libraryAcquisition } from '@/mobile/wiring/bridges/libraryToAcquisition';
import { libraryOffline } from '@/mobile/wiring/bridges/libraryToOffline';
import { libraryPlaylists } from '@/mobile/wiring/bridges/libraryToPlaylists';
import { settingsDownloads } from '@/mobile/wiring/bridges/settingsToOffline';
import { useSettingsClearHistory } from '@/mobile/wiring/bridges/settingsToSearchHistory';
import type { FeaturePortSet } from '@/mobile/wiring/httpFeaturePorts';

interface PortsProps {
  ports: FeaturePortSet;
  children: ReactNode;
}

interface DiscoveryPortsProps extends PortsProps {
  searchState: SearchStateStore;
}

interface FeaturePortsProps extends PortsProps {
  searchState: SearchStateStore;
  offline: Offline;
  acquisition: Acquisition;
}

interface OfflinePortsProps {
  offline: Offline;
  acquisition: Acquisition;
  children: ReactNode;
}

function DiscoveryPorts({ ports, searchState, children }: DiscoveryPortsProps): ReactElement {
  return (
    <DiscoveryProvider
      discover={ports.discover}
      favorites={ports.favorites}
      searchState={searchState}
      unreleasedHits={UnreleasedSearchHits}
      clearHistory={useDiscoveryClearHistory}
    >
      {children}
    </DiscoveryProvider>
  );
}

function CatalogPorts({
  ports,
  offline,
  acquisition,
  children,
}: PortsProps & OfflinePortsProps): ReactElement {
  const libraryPinned = useMemo(() => libraryOffline(offline), [offline]);
  const detailTracks = useMemo(() => detailAcquisition(acquisition), [acquisition]);
  const libraryTracks = useMemo(() => libraryAcquisition(acquisition), [acquisition]);
  return (
    <DetailProvider
      port={ports.detail}
      playlistSheet={detailPlaylistSheet}
      acquisition={detailTracks}
    >
      <LibraryProvider
        port={ports.library}
        playlists={libraryPlaylists}
        offline={libraryPinned}
        acquisition={libraryTracks}
      >
        {children}
      </LibraryProvider>
    </DetailProvider>
  );
}

function SharedPorts({ ports, children }: PortsProps): ReactElement {
  return (
    <PlaylistsProvider port={ports.playlists}>
      <SearchHistoryProvider port={ports.searchHistory}>{children}</SearchHistoryProvider>
    </PlaylistsProvider>
  );
}

export function FeaturePorts({
  ports,
  searchState,
  offline,
  acquisition,
  children,
}: FeaturePortsProps): ReactElement {
  const downloads = useMemo(() => settingsDownloads(offline), [offline]);
  return (
    <OfflineProvider offline={offline}>
      <AcquisitionProvider port={ports.acquisition} acquisition={acquisition}>
        <SharedPorts ports={ports}>
          <SettingsProvider
            port={ports.settings}
            clearHistory={useSettingsClearHistory}
            downloads={downloads}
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
  );
}
