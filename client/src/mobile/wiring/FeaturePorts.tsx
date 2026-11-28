import type { ReactElement, ReactNode } from 'react';

import { AcquisitionPortProvider } from '@shared/acquisition';
import { PlaylistsPortProvider } from '@shared/playlists';
import { DetailProvider, UnreleasedSearchHits } from '@features/detail';
import { DiscoveryProvider, type SearchStateStore } from '@features/discovery';
import { LibraryProvider } from '@features/library';
import { SearchHistoryProvider } from '@features/searchHistory';
import { SettingsProvider } from '@features/settings';

import { useDiscoveryClearHistory } from '@/mobile/wiring/bridges/discoveryToSearchHistory';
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
    <DetailProvider port={ports.detail}>
      <LibraryProvider port={ports.library}>{children}</LibraryProvider>
    </DetailProvider>
  );
}

function SharedPorts({ ports, children }: PortsProps): ReactElement {
  return (
    <AcquisitionPortProvider port={ports.acquisition}>
      <PlaylistsPortProvider port={ports.playlists}>
        <SearchHistoryProvider port={ports.searchHistory}>{children}</SearchHistoryProvider>
      </PlaylistsPortProvider>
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
