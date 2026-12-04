import { createHttpAcquisitionPort, type AcquisitionPort } from '@features/download';
import {
  createHttpDetailPort,
  createHttpDiscoverPort,
  createHttpFavoritesPort,
  createHttpSearchHistoryPort,
  type DetailPort,
  type DiscoverPort,
  type FavoritesPort,
  type SearchHistoryPort,
} from '@features/search';
import type { Telemetry } from '@shared/telemetry';
import {
  createHttpLibraryPort,
  createHttpPlaylistsPort,
  type LibraryAlerts,
  type LibraryPort,
  type PlaylistsPort,
} from '@features/library';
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
