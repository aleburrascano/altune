import { createHttpAcquisitionPort, type AcquisitionPort } from '@features/acquisition';
import { createHttpDetailPort, type DetailPort } from '@features/detail';
import {
  createHttpDiscoverPort,
  createHttpFavoritesPort,
  type DiscoverPort,
  type FavoritesPort,
} from '@features/discovery';
import type { Telemetry } from '@shared/telemetry';
import { createHttpLibraryPort, type LibraryAlerts, type LibraryPort } from '@features/library';
import { createHttpPlaylistsPort, type PlaylistsPort } from '@features/playlists';
import { createHttpSearchHistoryPort, type SearchHistoryPort } from '@features/searchHistory';
import { createHttpSettingsPort, type SettingsPort } from '@features/settings';
import type { Apis } from '@/mobile/wiring/apis';

export interface FeaturePortSet {
  acquisition: AcquisitionPort;
  detail: DetailPort;
  discover: DiscoverPort;
  favorites: FavoritesPort;
  library: LibraryPort;
  playlists: PlaylistsPort;
  searchHistory: SearchHistoryPort;
  settings: SettingsPort;
}

interface FeaturePortServices {
  telemetry: Pick<Telemetry, 'recordEvent' | 'onBackground'>;
  alerts: LibraryAlerts;
}

export function createHttpFeaturePorts(
  apis: Apis,
  { telemetry, alerts }: FeaturePortServices,
): FeaturePortSet {
  return {
    acquisition: createHttpAcquisitionPort(apis),
    detail: createHttpDetailPort(apis, telemetry),
    discover: createHttpDiscoverPort(apis),
    favorites: createHttpFavoritesPort(apis),
    library: createHttpLibraryPort(apis, alerts),
    playlists: createHttpPlaylistsPort(apis),
    searchHistory: createHttpSearchHistoryPort(apis),
    settings: createHttpSettingsPort(apis),
  };
}
