import type { ApiErrorCode } from '@shared/failure';
export interface paths {
  '/v1/audio-urls': {
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['ResolveAudioURLsRequest'];
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ResolveAudioURLsResponse'];
          };
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'catalog.batch_too_large'
                | 'catalog.invalid_track_id';
            };
          };
        };
        '413': SharedShape1;
        '429': SharedShape2;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/discovery/albums/{provider}/{externalId}/tracks': {
    get: {
      parameters: {
        query?: {
          artist?: string;
          ids?: string;
          limit?: number;
          mbid?: string;
          title?: string;
        };
        path: {
          provider: string;
          externalId: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/discovery/artists/{provider}/{externalId}/albums': SharedShape5;
  '/v1/discovery/artists/{provider}/{externalId}/content': {
    get: {
      parameters: {
        query?: {
          albums_limit?: number;
          ids?: string;
          tracks_limit?: number;
        };
        path: {
          provider: string;
          externalId: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/discovery/artists/{provider}/{externalId}/top-tracks': SharedShape5;
  '/v1/discovery/artists/{provider}/{externalId}/unreleased': {
    get: {
      parameters: {
        query?: {
          ids?: string;
          name?: string;
        };
        path: {
          provider: string;
          externalId: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/discovery/enrichment': {
    get: {
      parameters: {
        query: {
          kind: string;
          mbid?: string;
          subtitle?: string;
          title?: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/discovery/enrichment/deezer': SharedShape6;
  '/v1/discovery/events': SharedShape7;
  '/v1/discovery/favorites': {
    get: SharedShape9;
    put: SharedShape9;
    delete: SharedShape8;
  };
  '/v1/discovery/lyrics': SharedShape6;
  '/v1/discovery/search': {
    get: {
      parameters: {
        query: {
          kinds?: string;
          limit?: number;
          offset?: number;
          q: string;
          save_history?: string;
          search_id?: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/discovery/search-history': {
    get: {
      parameters: {
        query?: {
          limit?: number;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
    post: SharedShape8;
    delete: SharedShape8;
  };
  '/v1/discovery/suggest': {
    get: {
      parameters: {
        query: {
          limit?: number;
          q: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/discovery/tracks/{provider}/{externalId}/related': {
    get: {
      parameters: {
        query?: {
          limit?: number;
        };
        path: {
          provider: string;
          externalId: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/discovery/unreleased/search': {
    get: {
      parameters: {
        query?: {
          q?: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/events': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'text/event-stream': string;
          };
        };
      };
    };
  };
  '/v1/library/albums': {
    get: {
      parameters: SharedShape10;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListAlbumsResponse'];
          };
        };
        '400': SharedShape11;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/library/artists': {
    get: {
      parameters: SharedShape10;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListArtistsResponse'];
          };
        };
        '400': SharedShape11;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/playback/queue-state': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['QueueStateResponse'];
          };
        };
        '429': SharedShape12;
        '500': SharedShape3;
        '503': SharedShape13;
      };
    };
    put: {
      requestBody: {
        content: {
          'application/json': components['schemas']['SaveQueueRequest'];
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'request.invalid_body'
                | 'playback.position_ms_negative'
                | 'playback.queue_too_long'
                | 'playback.string_too_long'
                | 'playback.string_contains_nul'
                | 'playback.current_idx_out_of_range'
                | 'playback.current_track_id_missing'
                | 'playback.unknown_repeat_mode'
                | 'playback.unknown_source_kind'
                | 'playback.unrecognized_source_id'
                | 'playback.malformed_track_id'
                | 'playback.natural_order_mismatch';
            };
          };
        };
        '409': SharedShape14;
        '413': SharedShape1;
        '429': SharedShape12;
        '500': SharedShape3;
        '503': SharedShape13;
      };
    };
    delete: {
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '500': SharedShape3;
        '503': SharedShape13;
      };
    };
  };
  '/v1/playback/queue-state/position': {
    put: {
      requestBody: {
        content: {
          'application/json': components['schemas']['SaveQueuePositionRequest'];
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'request.invalid_body'
                | 'playback.position_ms_negative'
                | 'playback.current_idx_out_of_range'
                | 'playback.current_track_id_missing'
                | 'playback.string_too_long'
                | 'playback.string_contains_nul'
                | 'playback.malformed_track_id';
            };
          };
        };
        '409': SharedShape14;
        '413': SharedShape1;
        '429': SharedShape12;
        '500': SharedShape3;
        '503': SharedShape13;
      };
    };
  };
  '/v1/playlists': {
    get: {
      parameters: {
        query?: {
          limit?: number;
          offset?: number;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListPlaylistsResponse'];
          };
        };
        '400': SharedShape11;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['CreatePlaylistRequest'];
        };
      };
      responses: {
        '200': SharedShape15;
        '201': SharedShape15;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                'request.invalid_body' | 'catalog.validation_error' | 'catalog.too_many_playlists';
            };
          };
        };
        '413': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/playlists/{playlistId}': {
    get: {
      parameters: {
        path: {
          playlistId: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['PlaylistDetailResponse'];
          };
        };
        '400': SharedShape17;
        '404': SharedShape18;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
    delete: {
      parameters: {
        path: {
          playlistId: string;
        };
      };
      responses: SharedShape19;
    };
    patch: {
      parameters: {
        path: {
          playlistId: string;
        };
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['RenamePlaylistRequest'];
        };
      };
      responses: {
        '200': SharedShape15;
        '400': SharedShape20;
        '404': SharedShape18;
        '413': SharedShape1;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks': {
    post: {
      parameters: {
        path: {
          playlistId: string;
        };
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['AddTrackToPlaylistRequest'];
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'request.invalid_id'
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'catalog.playlist_full';
            };
          };
        };
        '404': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'catalog.playlist_not_found' | 'catalog.track_not_found';
            };
          };
        };
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'catalog.track_already_in_playlist';
            };
          };
        };
        '413': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
    delete: {
      parameters: {
        path: {
          playlistId: string;
        };
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['RemoveTracksFromPlaylistRequest'];
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['RemoveTracksFromPlaylistResponse'];
          };
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'request.invalid_id'
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'catalog.track_ids_required';
            };
          };
        };
        '404': SharedShape18;
        '413': SharedShape1;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks/batch': {
    post: {
      parameters: {
        path: {
          playlistId: string;
        };
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['AddTracksToPlaylistRequest'];
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['AddTracksToPlaylistResponse'];
          };
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'request.invalid_id'
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'catalog.track_ids_required'
                | 'catalog.playlist_full';
            };
          };
        };
        '404': SharedShape18;
        '413': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks/reorder': {
    patch: {
      parameters: {
        path: {
          playlistId: string;
        };
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['ReorderTracksRequest'];
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '400': SharedShape20;
        '404': SharedShape18;
        '413': SharedShape1;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks/{trackId}': {
    delete: {
      parameters: {
        path: {
          playlistId: string;
          trackId: string;
        };
      };
      responses: SharedShape19;
    };
  };
  '/v1/public/auth-failures': SharedShape7;
  '/v1/telemetry/events': SharedShape7;
  '/v1/tracks': {
    get: {
      parameters: SharedShape10;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListTracksResponse'];
          };
        };
        '400': SharedShape11;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['CreateTrackRequest'];
        };
      };
      responses: {
        '200': SharedShape21;
        '201': SharedShape21;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'request.invalid_body' | 'catalog.validation_error' | 'catalog.library_full';
            };
          };
        };
        '413': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/tracks/featured-backfill': {
    post: {
      parameters: {
        query?: {
          limit?: number;
          offset?: number;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['BackfillFeaturedResponse'];
          };
        };
        '400': SharedShape11;
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'catalog.backfill_in_progress';
            };
          };
        };
        '429': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'catalog.backfill_cooling_down';
            };
          };
        };
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/tracks/featuring': {
    get: {
      parameters: {
        query?: {
          deezer_id?: number;
          mbid?: string;
          name?: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListFeaturingResponse'];
          };
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'catalog.validation_error'
                | 'catalog.featured_artist_key_required'
                | 'catalog.invalid_deezer_id';
            };
          };
        };
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/tracks/{trackId}': {
    delete: {
      parameters: {
        path: {
          trackId: string;
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '400': SharedShape17;
        '404': SharedShape22;
        '500': SharedShape23;
        '503': SharedShape4;
      };
    };
  };
  '/v1/tracks/{trackId}/audio': {
    get: {
      parameters: {
        path: {
          trackId: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'audio/*': string;
          };
        };
        '206': {
          headers: Record<string, unknown>;
        };
        '400': SharedShape17;
        '404': SharedShape24;
        '429': SharedShape2;
        '500': SharedShape23;
        '503': SharedShape25;
      };
    };
  };
  '/v1/tracks/{trackId}/audio/recover': {
    post: {
      parameters: {
        path: {
          trackId: string;
        };
      };
      responses: {
        '202': {
          headers: Record<string, unknown>;
        };
        '400': SharedShape17;
        '404': SharedShape24;
        '429': SharedShape2;
        '500': SharedShape23;
        '503': SharedShape25;
      };
    };
  };
  '/v1/tracks/{trackId}/reacquire': SharedShape26;
  '/v1/tracks/{trackId}/retry': SharedShape26;
  '/v1/tracks/{trackId}/status': {
    get: {
      parameters: {
        path: {
          trackId: string;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['TrackStatusResponse'];
          };
        };
        '400': SharedShape17;
        '404': SharedShape22;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
  '/v1/tracks/{trackId}/track-number': {
    patch: {
      parameters: {
        path: {
          trackId: string;
        };
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['SetTrackNumberRequest'];
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '400': SharedShape20;
        '404': SharedShape22;
        '413': SharedShape1;
        '500': SharedShape3;
        '503': SharedShape4;
      };
    };
  };
}
export interface components {
  schemas: {
    AddTrackToPlaylistRequest: {
      track_id?: components['schemas']['UUID'];
    };
    AddTracksToPlaylistRequest: {
      track_ids?: components['schemas']['UUID'][];
    };
    AddTracksToPlaylistResponse: {
      added: number;
      skipped: number;
    };
    AlbumGroupDTO: {
      album: string;
      artist: string;
      artwork_url: null | string;
      key: string;
      most_recent_added_at: string;
      track_count: number;
      year: null | number;
    };
    ArtistGroupDTO: {
      artist: string;
      artwork_url: null | string;
      key: string;
      most_recent_added_at: string;
      track_count: number;
    };
    AudioURLDTO: {
      expires_at: string;
      track_id: components['schemas']['UUID'];
      url: string;
      version: string;
    };
    BackfillFeaturedResponse: {
      failed: number;
      next_offset: number;
      scanned: number;
      truncated: boolean;
      updated: number;
    };
    CatalogSourceRequest: {
      external_id?: string;
      provider?: string;
    };
    CreatePlaylistRequest: {
      name?: string;
    };
    CreateTrackRequest: {
      album?: null | string;
      album_artist?: null | string;
      artist?: string;
      artwork_url?: null | string;
      duration_seconds?: null | number;
      explicit?: null | boolean;
      featured_artists?: components['schemas']['FeaturedArtistRequest'][];
      genre?: null | string;
      isrc?: null | string;
      mbid?: null | string;
      source_url?: null | string;
      sources?: components['schemas']['CatalogSourceRequest'][];
      title?: string;
      track_number?: null | number;
      year?: null | number;
    };
    CurrentTrackResponse: {
      acquisition_status: string;
      artist: string;
      artwork_url: null | string;
      duration_seconds: null | number;
      id: string;
      title: string;
    };
    FeaturedArtistDTO: {
      deezer_id?: null | number;
      mbid?: null | string;
      name: string;
    };
    FeaturedArtistRequest: {
      deezer_id?: null | number;
      mbid?: null | string;
      name?: string;
    };
    ListAlbumsResponse: {
      items: components['schemas']['AlbumGroupDTO'][];
      total: number;
    };
    ListArtistsResponse: {
      items: components['schemas']['ArtistGroupDTO'][];
      total: number;
    };
    ListFeaturingResponse: {
      items: components['schemas']['TrackDTO'][];
      total: number;
    };
    ListPlaylistsResponse: {
      items: components['schemas']['PlaylistResponse'][];
      total: number;
    };
    ListTracksResponse: {
      has_more: boolean;
      items: components['schemas']['TrackDTO'][];
      limit: number;
      offset: number;
      total: number;
    };
    PlaylistDetailResponse: {
      created_at: string;
      id: components['schemas']['UUID'];
      name: string;
      preview_artwork_urls: string[];
      total_duration_seconds: number;
      track_count: number;
      tracks: components['schemas']['TrackDTO'][];
      updated_at: string;
    };
    PlaylistResponse: {
      created_at: string;
      id: components['schemas']['UUID'];
      name: string;
      preview_artwork_urls: string[];
      track_count: number;
      updated_at: string;
    };
    Problem: {
      code: ApiErrorCode;
      detail: string;
      instance?: string;
      status: number;
      title: string;
      type: string;
    };
    QueueSourceDTO:
      | components['schemas']['QueueSourceLibraryDTO']
      | components['schemas']['QueueSourcePlaylistDTO']
      | components['schemas']['QueueSourceSearchDTO'];
    QueueSourceKind: 'library' | 'playlist' | 'search';
    QueueSourceLibraryDTO: {
      kind: 'library';
    };
    QueueSourcePlaylistDTO: {
      kind: 'playlist';
      name?: string;
      playlist_id: string;
    };
    QueueSourceRequest: {
      kind: components['schemas']['QueueSourceKind'];
      name?: string;
      playlist_id?: string;
      query?: string;
    };
    QueueSourceSearchDTO: {
      kind: 'search';
      query?: string;
    };
    QueueStateResponse: {
      current_index: number;
      current_track?: components['schemas']['CurrentTrackResponse'];
      current_track_unavailable?: boolean;
      natural_order: string[];
      position_ms: number;
      repeat_mode: string;
      shuffled: boolean;
      source: null | components['schemas']['QueueSourceDTO'];
      source_id: string;
      track_ids: string[];
    };
    RemoveTracksFromPlaylistRequest: {
      track_ids?: components['schemas']['UUID'][];
    };
    RemoveTracksFromPlaylistResponse: {
      removed: number;
    };
    RenamePlaylistRequest: {
      name?: string;
    };
    ReorderTracksRequest: {
      track_ids?: components['schemas']['UUID'][];
    };
    ResolveAudioURLsRequest: {
      track_ids?: string[];
    };
    ResolveAudioURLsResponse: {
      prefetch_enabled: boolean;
      urls: components['schemas']['AudioURLDTO'][];
    };
    SaveQueuePositionRequest: {
      current_index?: number;
      current_track_id?: string;
      position_ms?: number;
    };
    SaveQueueRequest: {
      current_index?: number;
      natural_order?: string[];
      position_ms?: number;
      repeat_mode?: string;
      shuffled?: boolean;
      source?: null | components['schemas']['QueueSourceRequest'];
      source_id?: string;
      track_ids?: string[];
    };
    SetTrackNumberRequest: {
      track_number?: number;
    };
    TrackDTO: {
      acquisition_status: string;
      added_at: string;
      album: null | string;
      album_artist?: null | string;
      artist: string;
      artwork_url: null | string;
      duration_seconds: null | number;
      failure_message?: null | string;
      failure_reason?: null | string;
      featured_artists?: components['schemas']['FeaturedArtistDTO'][];
      genre?: null | string;
      id: components['schemas']['UUID'];
      isrc?: null | string;
      title: string;
      track_number?: null | number;
      year?: null | number;
    };
    TrackStatusResponse: {
      acquisition_status: string;
      failure_reason?: null | string;
      id: components['schemas']['UUID'];
    };
    UUID: string;
  };
  responses: never;
  parameters: never;
  requestBodies: never;
  headers: never;
  pathItems: never;
}
type SharedShape1 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.too_large';
    };
  };
};
type SharedShape2 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.audio_rate_limited';
    };
  };
};
type SharedShape3 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'internal';
    };
  };
};
type SharedShape4 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.temporarily_unavailable';
    };
  };
};
type SharedShape5 = {
  get: {
    parameters: {
      query?: {
        ids?: string;
        limit?: number;
      };
      path: {
        provider: string;
        externalId: string;
      };
    };
    responses: {
      '200': {
        headers: Record<string, unknown>;
      };
    };
  };
};
type SharedShape6 = {
  get: {
    parameters: {
      query: {
        kind: string;
        subtitle?: string;
        title: string;
      };
    };
    responses: {
      '200': {
        headers: Record<string, unknown>;
      };
    };
  };
};
type SharedShape8 = {
  responses: {
    '204': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape7 = {
  post: SharedShape8;
};
type SharedShape9 = {
  responses: {
    '200': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape10 = {
  query?: {
    limit?: number;
    offset?: number;
    q?: string;
    sort?: string;
  };
};
type SharedShape11 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.validation_error';
    };
  };
};
type SharedShape12 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.rate_limited';
    };
  };
};
type SharedShape13 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.unavailable';
    };
  };
};
type SharedShape14 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
    };
  };
};
type SharedShape15 = {
  headers: Record<string, unknown>;
  content: {
    'application/json': components['schemas']['PlaylistResponse'];
  };
};
type SharedShape16 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.write_rate_limited';
    };
  };
};
type SharedShape17 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.invalid_id';
    };
  };
};
type SharedShape18 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.playlist_not_found';
    };
  };
};
type SharedShape19 = {
  '204': {
    headers: Record<string, unknown>;
  };
  '400': SharedShape17;
  '404': SharedShape18;
  '500': SharedShape3;
  '503': SharedShape4;
};
type SharedShape20 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.invalid_id' | 'request.invalid_body' | 'catalog.validation_error';
    };
  };
};
type SharedShape21 = {
  headers: Record<string, unknown>;
  content: {
    'application/json': components['schemas']['TrackDTO'];
  };
};
type SharedShape22 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.track_not_found';
    };
  };
};
type SharedShape23 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'internal' | 'catalog.audio_orphaned';
    };
  };
};
type SharedShape24 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.track_not_found' | 'catalog.audio_not_available';
    };
  };
};
type SharedShape25 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.temporarily_unavailable' | 'catalog.audio_temporarily_unavailable';
    };
  };
};
type SharedShape26 = {
  post: {
    parameters: {
      path: {
        trackId: string;
      };
    };
    responses: {
      '202': {
        headers: Record<string, unknown>;
      };
    };
  };
};
