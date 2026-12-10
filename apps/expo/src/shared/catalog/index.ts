export {
  OPTIMISTIC_TRACK_ID_PREFIX,
  asFavoriteKey,
  asOptimisticTrackId,
  asPlaylistId,
  asTrackId,
  asUserId,
  idPathSegment,
  isSafeId,
  parsePlaylistId,
  parseTrackId,
  parseTrackIds,
  sourceIdList,
  userIdOrNull,
} from '@shared/catalog/core/ids';
export type { FavoriteKey, PlaylistId, TrackId, UserId } from '@shared/catalog/core/ids';
export { ACQUISITION_STATUSES, parseAcquisitionStatus } from '@shared/catalog/core/track/response';
export type {
  AcquisitionStatus,
  CatalogSourceRef,
  CreateTrackRequest,
  FailedAcquisition,
  FeaturedArtist,
  ListTracksResponse,
  TrackAcquisition,
  TrackFields,
  TrackResponse,
} from '@shared/catalog/core/track/response';
export type {
  AddTracksToPlaylistRequest,
  AddTracksToPlaylistResponse,
  CreatePlaylistRequest,
  ListPlaylistsResponse,
  PlaylistDetailResponse,
  PlaylistResponse,
  RemoveTracksFromPlaylistRequest,
  RemoveTracksFromPlaylistResponse,
} from '@shared/catalog/core/playlistResponse';
export {
  acquisitionOf,
  canRetry,
  isFailed,
  isFailedTrack,
  isPending,
  isReady,
  toFailed,
  toPending,
  toReady,
  toTrackStatus,
} from '@shared/catalog/core/track/acquisition';
export type {
  AcquisitionTransition,
  TrackStatus,
  WireTrackStatus,
} from '@shared/catalog/core/track/acquisition';
export type {
  UnreleasedAudioLink,
  UnreleasedSearchHit,
  UnreleasedTrack,
  UnreleasedVersion,
} from '@shared/catalog/core/unreleased';
export { featuredArtistsFromExtras, withFeaturing } from '@shared/catalog/core/featuredArtists';
export { trackToDiscoveryResult } from '@shared/catalog/core/track/toDiscoveryResult';
export {
  DISCOVERY_CONFIDENCES,
  DISCOVERY_KINDS,
  PROVIDER_STATUSES,
} from '@shared/catalog/core/discoveryResult';
export type {
  DiscoveryConfidence,
  DiscoveryKind,
  DiscoveryProviderInfo,
  DiscoveryProviderStatus,
  DiscoveryResult,
  DiscoverySearchHistoryResponse,
  DiscoverySearchResponse,
  DiscoverySource,
  DiscoverySuggestResponse,
  DiscoverySuggestion,
  RelatedGroup,
  ResultSection,
  SearchHistoryItem,
} from '@shared/catalog/core/discoveryResult';
export {
  buildPlayableQueue,
  canPlay,
  toPlaybackTrack,
  parseTrackKey,
  trackKey,
} from '@shared/catalog/core/playbackTrack';
export type { PlaybackSource, PlaybackTrack, TrackKey } from '@shared/catalog/core/playbackTrack';
export { isCurrentlyPlaying, playingLibraryTrackId } from '@shared/catalog/core/playbackState';
export type {
  PlaybackErrorKind,
  PlaybackState,
  PlaybackStatus,
  QueueTransport,
  TrackPlayback,
} from '@shared/catalog/core/playbackState';
export { getPreviewUrl, isPlayablePreviewUrl } from '@shared/catalog/core/previewUrl';
