import { createHttpAcquisitionPort, type AcquisitionPort } from '@features/acquisition';
import { createHttpDetailPort, type DetailPort } from '@features/detail';
import {
  createHttpDiscoverPort,
  createHttpFavoritesPort,
  type DiscoverPort,
  type FavoritesPort,
} from '@features/discovery';
import { createHttpLibraryPort, type LibraryPort } from '@features/library';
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

export function createHttpFeaturePorts(apis: Apis): FeaturePortSet {
  return {
    acquisition: createHttpAcquisitionPort(apis),
    detail: createHttpDetailPort(apis),
    discover: createHttpDiscoverPort(apis),
    favorites: createHttpFavoritesPort(apis),
    library: createHttpLibraryPort(apis),
    playlists: createHttpPlaylistsPort(apis),
    searchHistory: createHttpSearchHistoryPort(apis),
    settings: createHttpSettingsPort(apis),
  };
}
