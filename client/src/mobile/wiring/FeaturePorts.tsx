import { useMemo, type ReactElement, type ReactNode } from 'react';

import { AcquisitionProvider, type Acquisition } from '@features/acquisition';
import {
  DetailProvider,
  UnreleasedSearchHits,
  type DetailPlayer,
  type DetailQueue,
} from '@features/detail';
import {
  DiscoveryProvider,
  type DiscoveryPlayer,
  type SearchStateStore,
} from '@features/discovery';
import { LibraryProvider, type LibraryPlayer, type LibraryQueue } from '@features/library';
import { OfflineProvider, type Offline } from '@features/offline';
import { PlaylistsProvider } from '@features/playlists';
import { QueueProvider, type QueueStore } from '@features/queue';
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

export interface FeaturePlayers {
  library: LibraryPlayer;
  detail: DetailPlayer;
  discovery: DiscoveryPlayer;
}

export interface FeatureQueues {
  library: LibraryQueue;
  detail: DetailQueue;
}

interface DiscoveryPortsProps extends PortsProps {
  searchState: SearchStateStore;
  player: DiscoveryPlayer;
}

interface FeaturePortsProps extends PortsProps {
  searchState: SearchStateStore;
  offline: Offline;
  acquisition: Acquisition;
  players: FeaturePlayers;
  queues: FeatureQueues;
  queueStore: QueueStore;
}

interface OfflinePortsProps {
  offline: Offline;
  acquisition: Acquisition;
  players: Pick<FeaturePlayers, 'library' | 'detail'>;
  queues: FeatureQueues;
  children: ReactNode;
}

function DiscoveryPorts({
  ports,
  searchState,
  player,
  children,
}: DiscoveryPortsProps): ReactElement {
  return (
    <DiscoveryProvider
      discover={ports.discover}
      favorites={ports.favorites}
      searchState={searchState}
      unreleasedHits={UnreleasedSearchHits}
      clearHistory={useDiscoveryClearHistory}
      player={player}
    >
      {children}
    </DiscoveryProvider>
  );
}

function CatalogPorts({
  ports,
  offline,
  acquisition,
  players,
  queues,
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
      player={players.detail}
      queue={queues.detail}
    >
      <LibraryProvider
        port={ports.library}
        playlists={libraryPlaylists}
        offline={libraryPinned}
        acquisition={libraryTracks}
        player={players.library}
        queue={queues.library}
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
  players,
  queues,
  queueStore,
  children,
}: FeaturePortsProps): ReactElement {
  const downloads = useMemo(() => settingsDownloads(offline), [offline]);
  return (
    <QueueProvider store={queueStore}>
      <OfflineProvider offline={offline}>
        <AcquisitionProvider port={ports.acquisition} acquisition={acquisition}>
          <SharedPorts ports={ports}>
            <SettingsProvider
              port={ports.settings}
              clearHistory={useSettingsClearHistory}
              downloads={downloads}
            >
              <CatalogPorts
                ports={ports}
                offline={offline}
                acquisition={acquisition}
                players={players}
                queues={queues}
              >
                <DiscoveryPorts ports={ports} searchState={searchState} player={players.discovery}>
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
