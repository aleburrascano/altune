export { ApiError, NetworkError } from '@shared/failure';
export {
  apiFetch,
  apiSendWithoutSession,
  openStreamRequest,
} from '@shared/apiClient/adapters/http';
export { ENDPOINT_LIMITS } from '@shared/apiClient/core/endpointLimits';

export {
  backfillFeaturedArtists,
  createTrack,
  deleteTrack,
  getAllTracks,
  getTracks,
  listTracksFeaturing,
  parseTrackResponse,
  reacquireTrack,
  retryAcquisition,
  parseTrackResponseLenient,
} from '@shared/apiClient/adapters/tracks';
export { CORRELATION_HEADER, newCorrelationId } from '@shared/apiClient/adapters/correlationId';
export type {
  QueueSourceRequestWire,
  QueueSourceWire,
  QueueStateCurrentTrack,
  QueueStateResponse,
  SaveQueueStateRequest,
} from '@shared/apiClient/adapters/playback';
export {
  clearSearchHistory,
  listSearchHistory,
  recordSearchHistory,
  searchDiscovery,
  suggestDiscovery,
} from '@shared/apiClient/adapters/discovery';
export type {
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
export {
  audioRequestHeaders,
  audioStreamUrl,
  fetchAudioUrls,
  recoverAudio,
} from '@shared/apiClient/adapters/audio';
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
export {
  getAlbumTracks,
  getArtistContent,
  getDeezerEnrichment,
  getEnrichment,
  getRelatedTracks,
  getUnreleasedTracks,
  searchUnreleasedTracks,
} from '@shared/apiClient/adapters/enrichment';
export { addFavorite, listFavorites, removeFavorite } from '@shared/apiClient/adapters/favorites';
export { getLibraryAlbums, getLibraryArtists } from '@shared/apiClient/adapters/library';
export { getLyrics } from '@shared/apiClient/adapters/lyrics';
export { getQueueState, saveQueueState } from '@shared/apiClient/adapters/playback';
export {
  addTracksToPlaylist,
  createPlaylist,
  deletePlaylist,
  getPlaylist,
  getPlaylists,
  removeTracksFromPlaylist,
  renamePlaylist,
} from '@shared/apiClient/adapters/playlists';
export type { PlaylistPage } from '@shared/apiClient/adapters/playlists';
