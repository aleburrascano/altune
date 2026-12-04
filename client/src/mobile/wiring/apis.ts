import {
  createAudioApi,
  createDiscoveryApi,
  createEnrichmentApi,
  createFavoritesApi,
  createLibraryApi,
  createLyricsApi,
  createPlaybackApi,
  createPlaylistsApi,
  createTracksApi,
  type ApiClient,
} from '@shared/apiClient';

export function createApis(client: ApiClient) {
  return {
    audio: createAudioApi(client),
    discovery: createDiscoveryApi(client),
    enrichment: createEnrichmentApi(client),
    favorites: createFavoritesApi(client),
    library: createLibraryApi(client),
    lyrics: createLyricsApi(client),
    playback: createPlaybackApi(client),
    playlists: createPlaylistsApi(client),
    tracks: createTracksApi(client),
  };
}

export type Apis = ReturnType<typeof createApis>;
