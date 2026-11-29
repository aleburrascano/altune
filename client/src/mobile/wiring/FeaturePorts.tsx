import { useMemo, type ReactElement, type ReactNode } from 'react';

import { AcquisitionPortProvider } from '@shared/acquisition';
import { DetailProvider, UnreleasedSearchHits } from '@features/detail';
import { DiscoveryProvider, type SearchStateStore } from '@features/discovery';
import { LibraryProvider } from '@features/library';
import { OfflineProvider, type Offline } from '@features/offline';
import { PlaylistsProvider } from '@features/playlists';
import { SearchHistoryProvider } from '@features/searchHistory';
import { SettingsProvider } from '@features/settings';

import { detailPlaylistSheet } from '@/mobile/wiring/bridges/detailToPlaylists';
import { useDiscoveryClearHistory } from '@/mobile/wiring/bridges/discoveryToSearchHistory';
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
}

interface OfflinePortsProps {
  offline: Offline;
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

function CatalogPorts({ ports, offline, children }: PortsProps & OfflinePortsProps): ReactElement {
  const libraryPinned = useMemo(() => libraryOffline(offline), [offline]);
  return (
    <DetailProvider port={ports.detail} playlistSheet={detailPlaylistSheet}>
      <LibraryProvider port={ports.library} playlists={libraryPlaylists} offline={libraryPinned}>
        {children}
      </LibraryProvider>
    </DetailProvider>
  );
}

function SharedPorts({ ports, children }: PortsProps): ReactElement {
  return (
    <AcquisitionPortProvider port={ports.acquisition}>
      <PlaylistsProvider port={ports.playlists}>
        <SearchHistoryProvider port={ports.searchHistory}>{children}</SearchHistoryProvider>
      </PlaylistsProvider>
    </AcquisitionPortProvider>
  );
}

export function FeaturePorts({
  ports,
  searchState,
  offline,
  children,
}: FeaturePortsProps): ReactElement {
  const downloads = useMemo(() => settingsDownloads(offline), [offline]);
  return (
    <OfflineProvider offline={offline}>
      <SharedPorts ports={ports}>
        <SettingsProvider
          port={ports.settings}
          clearHistory={useSettingsClearHistory}
          downloads={downloads}
        >
          <CatalogPorts ports={ports} offline={offline}>
            <DiscoveryPorts ports={ports} searchState={searchState}>
              {children}
            </DiscoveryPorts>
          </CatalogPorts>
        </SettingsProvider>
      </SharedPorts>
    </OfflineProvider>
  );
}
