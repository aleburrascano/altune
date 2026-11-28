import type { ReactElement, ReactNode } from 'react';

import { AcquisitionPortProvider } from '@shared/acquisition';
import { DetailProvider, UnreleasedSearchHits } from '@features/detail';
import { DiscoveryProvider, type SearchStateStore } from '@features/discovery';
import { LibraryProvider } from '@features/library';
import { PlaylistsProvider } from '@features/playlists';
import { SearchHistoryProvider } from '@features/searchHistory';
import { SettingsProvider } from '@features/settings';

import { detailPlaylistSheet } from '@/mobile/wiring/bridges/detailToPlaylists';
import { useDiscoveryClearHistory } from '@/mobile/wiring/bridges/discoveryToSearchHistory';
import { libraryPlaylists } from '@/mobile/wiring/bridges/libraryToPlaylists';
import { useSettingsClearHistory } from '@/mobile/wiring/bridges/settingsToSearchHistory';
import type { FeaturePortSet } from '@/mobile/wiring/httpFeaturePorts';

interface PortsProps {
  ports: FeaturePortSet;
  children: ReactNode;
}

interface FeaturePortsProps extends PortsProps {
  searchState: SearchStateStore;
}

function DiscoveryPorts({ ports, searchState, children }: FeaturePortsProps): ReactElement {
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

function CatalogPorts({ ports, children }: PortsProps): ReactElement {
  return (
    <DetailProvider port={ports.detail} playlistSheet={detailPlaylistSheet}>
      <LibraryProvider port={ports.library} playlists={libraryPlaylists}>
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

export function FeaturePorts({ ports, searchState, children }: FeaturePortsProps): ReactElement {
  return (
    <SharedPorts ports={ports}>
      <SettingsProvider port={ports.settings} clearHistory={useSettingsClearHistory}>
        <CatalogPorts ports={ports}>
          <DiscoveryPorts ports={ports} searchState={searchState}>
            {children}
          </DiscoveryPorts>
        </CatalogPorts>
      </SettingsProvider>
    </SharedPorts>
  );
}
