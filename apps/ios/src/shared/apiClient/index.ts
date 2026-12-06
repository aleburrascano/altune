import type { createAudioApi } from '@shared/apiClient/adapters/audio';
import type { createDiscoveryApi } from '@shared/apiClient/adapters/discovery';
import type { createEnrichmentApi } from '@shared/apiClient/adapters/enrichment';
import type { createFavoritesApi } from '@shared/apiClient/adapters/favorites';
import type { createLibraryApi } from '@shared/apiClient/adapters/library';
import type { createLyricsApi } from '@shared/apiClient/adapters/lyrics';
import type { createPlaybackApi } from '@shared/apiClient/adapters/playback';
import type { createPlaylistsApi } from '@shared/apiClient/adapters/playlists';
import type { createTracksApi } from '@shared/apiClient/adapters/tracks';

export { ApiError, NetworkError } from '@shared/failure';
export { createApiClient, openStreamRequest, systemFetch } from '@shared/apiClient/adapters/http';
export type {
  ApiAuth,
  ApiDevice,
  ApiClient,
  ApiClientConfig,
  ApiSessionExpiry,
} from '@shared/apiClient/adapters/http';
export { ENDPOINT_LIMITS } from '@shared/apiClient/core/endpointLimits';

export { createAudioApi } from '@shared/apiClient/adapters/audio';
export { createDiscoveryApi } from '@shared/apiClient/adapters/discovery';
export { createEnrichmentApi } from '@shared/apiClient/adapters/enrichment';
export { createFavoritesApi } from '@shared/apiClient/adapters/favorites';
export { createLibraryApi } from '@shared/apiClient/adapters/library';
export { createLyricsApi } from '@shared/apiClient/adapters/lyrics';
export { createPlaybackApi } from '@shared/apiClient/adapters/playback';
export { createPlaylistsApi } from '@shared/apiClient/adapters/playlists';
export { createTracksApi } from '@shared/apiClient/adapters/tracks';

export type AudioApi = ReturnType<typeof createAudioApi>;
export type DiscoveryApi = ReturnType<typeof createDiscoveryApi>;
export type EnrichmentApi = ReturnType<typeof createEnrichmentApi>;
export type FavoritesApi = ReturnType<typeof createFavoritesApi>;
export type LibraryApi = ReturnType<typeof createLibraryApi>;
export type LyricsApi = ReturnType<typeof createLyricsApi>;
export type PlaybackApi = ReturnType<typeof createPlaybackApi>;
export type PlaylistsApi = ReturnType<typeof createPlaylistsApi>;
export type TracksApi = ReturnType<typeof createTracksApi>;

export { parseTrackResponse, parseTrackResponseLenient } from '@shared/apiClient/adapters/tracks';
export { CORRELATION_HEADER } from '@shared/apiClient/adapters/correlationId';
export type {
  QueueSourceRequestWire,
  QueueSourceWire,
  QueueStateCurrentTrack,
  QueueStateResponse,
  SaveQueueStateRequest,
} from '@shared/apiClient/adapters/playback';
export type {
  AlbumTracksRequest,
  ArtistContentOptions,
  ArtistContentResponse,
  ContentFetchResponse,
  DeezerEnrichmentResponse,
  EnrichmentResponse,
  UnreleasedAudioLink,
  UnreleasedSearchHit,
  UnreleasedTrack,
  UnreleasedTracksResponse,
  UnreleasedVersion,
} from '@shared/apiClient/adapters/enrichment';
export type {
  LibraryQuery,
  LibrarySort,
  ListAlbumsResponse,
  ListArtistsResponse,
} from '@shared/apiClient/adapters/library';
export type { components as WireComponents } from '@shared/apiClient/core/wire.generated';
export type {
  Favorite,
  FavoriteRef,
  FavoriteTarget,
  FavoritesResponse,
} from '@shared/apiClient/adapters/favorites';
export type { ResolvedAudioUrl } from '@shared/apiClient/adapters/audio';
export type { LyricsResponse, SyncedLine } from '@shared/apiClient/adapters/lyrics';
export {
  asArray,
  asBoolean,
  asNumber,
  asOptionalString,
  asRecord,
  asString,
  asStringArray,
  finiteNumberOrNull,
  isRecord,
  member,
  nonEmptyTextOrNull,
  stringArrayOrNull,
  textOrNull,
  nullableBoolean,
  nullableNumber,
  nullableString,
  parseErrorBody,
} from '@shared/apiClient/core/wireDecoders';
export type { BackfillFeaturedResult } from '@shared/apiClient/adapters/tracks';
export type { PlaylistPage } from '@shared/apiClient/adapters/playlists';
