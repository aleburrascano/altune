import { fetchAudioUrls, retryAcquisition } from '@shared/apiClient';
import type { AcquisitionPort } from '@shared/acquisition';
import type { OfflinePort } from '@shared/offline';
import { httpDetailPort, type DetailPort } from '@features/detail';
import {
  httpDiscoverPort,
  httpFavoritesPort,
  type DiscoverPort,
  type FavoritesPort,
} from '@features/discovery';
import { httpLibraryPort, type LibraryPort } from '@features/library';
import { httpPlaylistsPort, type PlaylistsPort } from '@features/playlists';
import { httpSearchHistoryPort, type SearchHistoryPort } from '@features/searchHistory';
import { httpSettingsPort, type SettingsPort } from '@features/settings';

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

export const httpFeaturePorts: FeaturePortSet = {
  acquisition: {
    retryAcquisition: (...args) => retryAcquisition(...args),
  },
  detail: httpDetailPort,
  discover: httpDiscoverPort,
  favorites: httpFavoritesPort,
  library: httpLibraryPort,
  playlists: httpPlaylistsPort,
  searchHistory: httpSearchHistoryPort,
  settings: httpSettingsPort,
};

export const httpOfflinePort: OfflinePort = {
  fetchAudioUrls: (...args) => fetchAudioUrls(...args),
};
