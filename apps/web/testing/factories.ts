import type { components } from '@generated/wire.generated';
import { Factory } from '@testing/factory';

type Schemas = components['schemas'];

const FAR_FUTURE_EXPIRY_S = 4_102_444_800;
const ONE_HOUR_S = 3600;
const LONG_AGO = '2026-01-01T00:00:00Z';

export const identityBodyFactory = Factory.define<Schemas['IdentityBody']>(() => ({
  id: 'user-1',
  user_id: 'user-1',
  identity_id: 'identity-1',
  identity_data: {},
  provider: 'email',
  email: 'ada@example.com',
  last_sign_in_at: LONG_AGO,
  created_at: LONG_AGO,
  updated_at: LONG_AGO,
}));

export const userBodyFactory = Factory.define<Schemas['UserBody']>(() => ({
  id: 'user-1',
  aud: 'authenticated',
  role: 'authenticated',
  email: 'ada@example.com',
  email_confirmed_at: LONG_AGO,
  phone: '',
  confirmed_at: LONG_AGO,
  last_sign_in_at: LONG_AGO,
  app_metadata: null,
  user_metadata: null,
  identities: [],
  created_at: LONG_AGO,
  updated_at: LONG_AGO,
  is_anonymous: false,
}));

export const tokenBodyFactory = Factory.define<Schemas['TokenBody']>(() => ({
  access_token: 'access-1',
  token_type: 'bearer',
  expires_in: ONE_HOUR_S,
  expires_at: FAR_FUTURE_EXPIRY_S,
  user: userBodyFactory.build(),
}));

export const searchResultFactory = Factory.define<Schemas['SearchResultDTO']>(() => ({
  confidence: 'high',
  extras: {},
  favorite_key: 'fav-1',
  identity_key: 'id-1',
  kind: 'track',
  result_signature: 'sig-1',
  sources: [{ provider: 'deezer', external_id: '100', url: 'https://example.com/100' }],
  subtitle: 'Ada Artist',
  title: 'First Light',
}));

export const favoriteDtoFactory = Factory.define<Schemas['FavoriteDTO']>(() => ({
  key: 'fav-1',
  kind: 'track',
  title: 'First Light',
  subtitle: 'Ada Artist',
}));

export const favoritesResponseFactory = Factory.define<Schemas['FavoritesResponse']>(() => ({
  items: [],
  total: 0,
}));

export const discoverySearchResponseFactory = Factory.define<Schemas['DiscoverySearchResponse']>(
  () => ({
    cache: { fetched_at: null, hit: false },
    has_more: false,
    offset: 0,
    partial: false,
    providers: [],
    query: 'first light',
    query_norm: 'first light',
    results: [],
    search_id: 'search-1',
    sections: [],
    total: 0,
  }),
);

export const foundItemFactory = Factory.define<Schemas['FoundItemDTO']>(() => ({
  artists: ['Ada Artist'],
  explicit: false,
  favorite_key: 'ada artist|first light',
  identity_key: 'first light|ada artist',
  kind: 'track',
  sources: [
    { provider: 'youtube', external_id: 'v1', url: 'https://music.youtube.com/watch?v=v1' },
  ],
  title: 'First Light',
}));

export const findSectionFactory = Factory.define<Schemas['FindSectionDTO']>(() => ({
  has_more: false,
  items: [],
  kind: 'track',
}));

export const findResponseFactory = Factory.define<Schemas['FindResponse']>(() => ({
  query: 'first light',
  sections: [],
}));

export const trackDtoFactory = Factory.define<Schemas['TrackDTO']>(() => ({
  acquisition_status: 'ready',
  added_at: LONG_AGO,
  album: 'Dawn',
  album_identity_key: 'album-identity-1',
  artist: 'Ada Artist',
  artist_identity_key: 'artist-identity-1',
  artwork_url: null,
  duration_seconds: 215,
  id: 'track-1',
  identity_key: 'id-1',
  title: 'First Light',
}));

export const listTracksResponseFactory = Factory.define<Schemas['ListTracksResponse']>(() => ({
  has_more: false,
  items: [],
  limit: 50,
  offset: 0,
  total: 0,
}));

export const listFeaturingResponseFactory = Factory.define<Schemas['ListFeaturingResponse']>(
  () => ({ items: [], total: 0 }),
);

export const backfillFeaturedResponseFactory = Factory.define<Schemas['BackfillFeaturedResponse']>(
  () => ({
    failed: 0,
    next_offset: 0,
    scanned: 10,
    truncated: false,
    updated: 3,
  }),
);

export const albumGroupFactory = Factory.define<Schemas['AlbumGroupDTO']>(() => ({
  album: 'Dawn',
  artist: 'Ada Artist',
  artwork_url: null,
  identity_key: 'album-identity-1',
  key: 'album-key-1',
  most_recent_added_at: LONG_AGO,
  track_count: 3,
  year: 1999,
}));

export const artistGroupFactory = Factory.define<Schemas['ArtistGroupDTO']>(() => ({
  artist: 'Ada Artist',
  artwork_url: null,
  identity_key: 'artist-identity-1',
  key: 'artist-key-1',
  most_recent_added_at: LONG_AGO,
  track_count: 5,
}));

export const playlistResponseFactory = Factory.define<Schemas['PlaylistResponse']>(() => ({
  created_at: LONG_AGO,
  id: 'playlist-1',
  name: 'Morning',
  preview_artwork_urls: [],
  track_count: 2,
  updated_at: LONG_AGO,
}));

export const playlistDetailFactory = Factory.define<Schemas['PlaylistDetailResponse']>(() => ({
  ...playlistResponseFactory.build(),
  total_duration_seconds: 600,
  tracks: [],
}));

export const audioUrlFactory = Factory.define<Schemas['AudioURLDTO']>(() => ({
  expires_at: '2030-01-01T01:00:00Z',
  track_id: 'track-1',
  url: 'https://audio.example.com/track-1.m4a',
  version: 'v1',
}));

export const syncedLineFactory = Factory.define<Schemas['SyncedLineDTO']>(() => ({
  duration: 2000,
  line: 'first line',
  milliseconds: 1000,
  timecode: '00:01.00',
}));

export const lyricsFactory = Factory.define<Schemas['LyricsResponseDTO']>(() => ({
  copyright: '',
  degraded: false,
  plain: '',
  synced_lines: [],
  writers: [],
}));

export const resolveAudioUrlsFactory = Factory.define<Schemas['ResolveAudioURLsResponse']>(() => ({
  prefetch_enabled: true,
  urls: [],
}));

export const queueStateFactory = Factory.define<Schemas['QueueStateResponse']>(() => ({
  current_index: 0,
  natural_order: ['track-1'],
  position_ms: 0,
  repeat_mode: 'off',
  shuffled: false,
  source_id: 'source-1',
  track_ids: ['track-1'],
}));

export const errorBodyFactory = Factory.define<Schemas['ErrorBody']>(() => ({
  code: 400,
  error_code: 'unexpected_failure',
  msg: 'the auth server refused the request',
}));

export const problemFactory = Factory.define<Schemas['Problem']>(() => ({
  type: 'urn:altune:problem:acquisition.job_in_flight',
  title: 'Conflict',
  status: 409,
  code: 'acquisition.job_in_flight',
  detail: 'refused',
}));

export const trackStatusFactory = Factory.define<Schemas['TrackStatusResponse']>(() => ({
  id: 'track-1',
  acquisition_status: 'ready',
  server_facts: {
    completed_at: LONG_AGO,
    elapsed_ms: 9_000,
    queue_wait_ms: 11,
    search_ms: 12,
    download_ms: 14,
    store_ms: 17,
  },
}));

export const runningDownloadFactory = Factory.define<Schemas['RunningDownloadResponse']>(() => ({
  track_id: 'track-1',
  title: 'First Light',
  artist: 'Ada Artist',
  stage: 'download',
}));

export const acquisitionStartedFrameFactory = Factory.define<
  Schemas['TrackAcquisitionStartedFrame']
>(() => ({
  id: 'evt-1',
  event: 'track_acquisition_started',
  data: { track_id: 'track-1', title: 'First Light', artist: 'Ada Artist' },
}));

export const acquisitionProgressFrameFactory = Factory.define<
  Schemas['TrackAcquisitionProgressFrame']
>(() => ({
  id: 'evt-2',
  event: 'track_acquisition_progress',
  data: { track_id: 'track-1', title: 'First Light', artist: 'Ada Artist', stage: 'download' },
}));

export const acquisitionCompletedFrameFactory = Factory.define<
  Schemas['TrackAcquisitionCompletedFrame']
>(() => ({
  id: 'evt-3',
  event: 'track_acquisition_completed',
  data: { track_id: 'track-1', audio_ref: 'audio/track-1.m4a' },
}));

export const acquisitionFailedFrameFactory = Factory.define<Schemas['TrackAcquisitionFailedFrame']>(
  () => ({
    id: 'evt-4',
    event: 'track_acquisition_failed',
    data: { track_id: 'track-1', reason: 'no_match_found' },
  }),
);

export const replaceFailedFrameFactory = Factory.define<Schemas['TrackReplaceFailedFrame']>(() => ({
  id: 'evt-5',
  event: 'track_replace_failed',
  data: { track_id: 'track-1', reason: 'storage_failed' },
}));

export const trackDeletedFrameFactory = Factory.define<Schemas['TrackDeletedFrame']>(() => ({
  id: 'evt-6',
  event: 'track_deleted',
  data: { track_id: 'track-1' },
}));

export const playlistCreatedFrameFactory = Factory.define<Schemas['PlaylistCreatedFrame']>(() => ({
  id: '11',
  event: 'playlist_created',
  data: { playlist_id: 'playlist-1', name: 'Morning' },
}));

export const playlistDeletedFrameFactory = Factory.define<Schemas['PlaylistDeletedFrame']>(() => ({
  id: '12',
  event: 'playlist_deleted',
  data: { playlist_id: 'playlist-1' },
}));

export const playlistRenamedFrameFactory = Factory.define<Schemas['PlaylistRenamedFrame']>(() => ({
  id: '13',
  event: 'playlist_renamed',
  data: { playlist_id: 'playlist-1', name: 'Evening' },
}));

export const playlistReorderedFrameFactory = Factory.define<Schemas['PlaylistReorderedFrame']>(
  () => ({
    id: '14',
    event: 'playlist_reordered',
    data: { playlist_id: 'playlist-1', track_ids: ['track-2', 'track-1'] },
  }),
);

export const trackAddedToPlaylistFrameFactory = Factory.define<
  Schemas['TrackAddedToPlaylistFrame']
>(() => ({
  id: '15',
  event: 'track_added_to_playlist',
  data: { playlist_id: 'playlist-1', track_id: 'track-3' },
}));

export const trackRemovedFromPlaylistFrameFactory = Factory.define<
  Schemas['TrackRemovedFromPlaylistFrame']
>(() => ({
  id: '16',
  event: 'track_removed_from_playlist',
  data: { playlist_id: 'playlist-1', track_id: 'track-1' },
}));

export const tracksAddedToPlaylistFrameFactory = Factory.define<
  Schemas['TracksAddedToPlaylistFrame']
>(() => ({
  id: '17',
  event: 'tracks_added_to_playlist',
  data: { playlist_id: 'playlist-1', track_ids: ['track-3', 'track-4'] },
}));

export const tracksRemovedFromPlaylistFrameFactory = Factory.define<
  Schemas['TracksRemovedFromPlaylistFrame']
>(() => ({
  id: '18',
  event: 'tracks_removed_from_playlist',
  data: { playlist_id: 'playlist-1', track_ids: ['track-1', 'track-2'] },
}));

export const resyncFrameFactory = Factory.define<Schemas['ResyncFrame']>(() => ({
  event: 'resync',
  data: {},
}));

export const contentFetchFactory = Factory.define<Schemas['ContentFetchResponseDTO']>(() => ({
  items: [],
  partial: false,
  provider_name: 'deezer',
  status: 'ok',
}));

export const enrichmentFactory = Factory.define<Schemas['EnrichmentResponseDTO']>(() => ({
  artwork_url: '',
  degraded: false,
  external_ids: null,
  genres: [],
  has_content: true,
  mbid: 'mb-1',
  primary_type: '',
  rating: 0,
  rating_votes: 0,
  secondary_types: [],
  year: 0,
}));

export const deezerEnrichmentFactory = Factory.define<Schemas['DeezerEnrichmentResponseDTO']>(
  () => ({
    bpm: 0,
    degraded: false,
    explicit: false,
    gain: 0,
    genres: [],
    has_content: true,
    label: '',
    record_type: 'album',
    upc: '',
  }),
);

export const relatedGroupFactory = Factory.define<Schemas['RelatedGroupDTO']>(() => ({
  items: [],
  related_to: 'Dawn',
  relationship: 'album_tracks',
}));

export const unreleasedVersionFactory = Factory.define<Schemas['UnreleasedVersionDTO']>(() => ({
  extras: {},
  title: 'Demo',
}));

export const unreleasedItemFactory = Factory.define<Schemas['UnreleasedItemDTO']>(() => ({
  audio_links: [],
  best_version_title: '',
  cover_url: null,
  extras: {},
  genius_id: null,
  genius_url: null,
  has_media: null,
  identity_key: 'u-1',
  off_streaming: false,
  quality: null,
  quality_rank: 0,
  release_date: null,
  title: 'Lost Demo',
  tracker_key: null,
}));

export const unreleasedResponseFactory = Factory.define<Schemas['UnreleasedResponseDTO']>(() => ({
  items: [],
  pending: false,
}));

export const unreleasedSearchItemFactory = Factory.define<Schemas['UnreleasedSearchItemDTO']>(
  () => ({
    ...unreleasedItemFactory.build(),
    artist: { provider: 'deezer', external_id: '1', name: 'Ada Artist' },
  }),
);

export const unreleasedSearchResponseFactory = Factory.define<
  Schemas['UnreleasedSearchResponseDTO']
>(() => ({ items: [] }));

export const suggestionFactory = Factory.define<Schemas['SuggestionDTO']>(() => ({
  kind: 'artist',
  popularity: 1,
  text: 'Ada Artist',
}));

export const suggestResponseFactory = Factory.define<Schemas['SuggestResponse']>(() => ({
  suggestions: [],
}));

export const searchHistoryItemFactory = Factory.define<Schemas['SearchHistoryItemDTO']>(() => ({
  executed_at: LONG_AGO,
  query: 'first light',
  query_norm: 'first light',
}));

export const searchHistoryResponseFactory = Factory.define<Schemas['SearchHistoryResponse']>(
  () => ({ items: [], total: 0 }),
);

export const artistAboutFactory = Factory.define<Schemas['ArtistAboutDTO']>(() => ({
  genres: [],
}));

export const artistSectionFactory = Factory.define<Schemas['ArtistSectionDTO']>(() => ({
  items: [],
  kind: 'albums',
}));

export const artistPageResponseFactory = Factory.define<Schemas['ArtistPageResponse']>(() => ({
  artist: artistAboutFactory.build(),
  partial: [],
  sections: [],
}));

export const albumFactory = Factory.define<Schemas['AlbumDTO']>(() => ({
  artists: ['Ada Artist'],
  explicit: false,
  genres: [],
  identity_key: 'dawn|ada artist',
  sources: [
    {
      provider: 'youtube',
      external_id: 'MPREb_dawnAlbum01',
      url: 'https://music.youtube.com/browse/MPREb_dawnAlbum01',
    },
  ],
  title: 'Dawn',
}));

export const albumTrackFactory = Factory.define<Schemas['AlbumTrackDTO']>(() => ({
  artists: ['Ada Artist'],
  explicit: false,
  sources: [
    {
      provider: 'youtube',
      external_id: 'dawnSong001',
      url: 'https://music.youtube.com/watch?v=dawnSong001',
    },
  ],
  title: 'Opening',
}));

export const problemFactory = Factory.define<Schemas['Problem']>(() => ({
  code: 'discovery.content_unserved',
  detail: 'YouTube Music has no album page for the id',
  status: 404,
  title: 'Not Found',
  type: 'about:blank',
}));

export const albumPageResponseFactory = Factory.define<Schemas['AlbumPageResponse']>(() => ({
  album: albumFactory.build(),
  tracks: [],
}));

export const providerStatusFactory = Factory.define<Schemas['ProviderStatusDTO']>(() => ({
  latency_ms: 0,
  provider: 'deezer',
  result_count: 0,
  status: 'ok',
}));

export const resultSectionFactory = Factory.define<Schemas['ResultSectionDTO']>(() => ({
  has_more: false,
  items: [],
  kind: 'track',
}));
