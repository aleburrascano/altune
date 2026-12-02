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
        '401': SharedShape1;
        '413': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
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
        path: SharedShape6;
      };
      responses: SharedShape7;
    };
  };
  '/v1/discovery/artists/{provider}/{externalId}/albums': SharedShape14;
  '/v1/discovery/artists/{provider}/{externalId}/content': {
    get: {
      parameters: {
        query?: {
          albums_limit?: number;
          ids?: string;
          tracks_limit?: number;
        };
        path: SharedShape6;
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ArtistContentResponseDTO'];
          };
        };
        '400': SharedShape8;
        '401': SharedShape1;
        '404': SharedShape9;
        '429': SharedShape10;
        '500': SharedShape4;
        '502': SharedShape11;
        '503': SharedShape12;
        '504': SharedShape13;
      };
    };
  };
  '/v1/discovery/artists/{provider}/{externalId}/top-tracks': SharedShape14;
  '/v1/discovery/artists/{provider}/{externalId}/unreleased': {
    get: {
      parameters: {
        query?: {
          ids?: string;
          name?: string;
        };
        path: SharedShape6;
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['UnreleasedResponseDTO'];
          };
        };
        '400': SharedShape8;
        '401': SharedShape1;
        '404': SharedShape9;
        '429': SharedShape10;
        '500': SharedShape4;
        '502': SharedShape11;
        '503': SharedShape12;
        '504': SharedShape13;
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
          content: {
            'application/json': components['schemas']['EnrichmentResponseDTO'];
          };
        };
        '400': SharedShape15;
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape16;
      };
    };
  };
  '/v1/discovery/enrichment/deezer': {
    get: {
      parameters: SharedShape17;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['DeezerEnrichmentResponseDTO'];
          };
        };
        '400': SharedShape15;
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape16;
      };
    };
  };
  '/v1/discovery/events': {
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['DiscoveryEventRequest'];
        };
      };
      responses: {
        '204': SharedShape18;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                | 'discovery.invalid_body'
                | 'discovery.invalid_event_type'
                | 'discovery.invalid_event';
            };
          };
        };
        '401': SharedShape1;
        '413': SharedShape2;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
  };
  '/v1/discovery/favorites': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['FavoritesResponse'];
          };
        };
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
    put: {
      requestBody: SharedShape20;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['FavoriteDTO'];
          };
        };
        '400': SharedShape21;
        '401': SharedShape1;
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.favorites_full';
            };
          };
        };
        '413': SharedShape2;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
    delete: {
      requestBody: SharedShape20;
      responses: {
        '204': SharedShape18;
        '400': SharedShape21;
        '401': SharedShape1;
        '413': SharedShape2;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
  };
  '/v1/discovery/lyrics': {
    get: {
      parameters: SharedShape17;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['LyricsResponseDTO'];
          };
        };
        '400': SharedShape15;
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape16;
      };
    };
  };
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
          content: {
            'application/json': components['schemas']['DiscoverySearchResponse'];
          };
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.q_required' | 'discovery.invalid_param' | 'discovery.invalid_kind';
            };
          };
        };
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.all_providers_failed' | 'auth.unavailable';
            };
          };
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
          content: {
            'application/json': components['schemas']['SearchHistoryResponse'];
          };
        };
        '400': SharedShape22;
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['RecordSearchHistoryRequest'];
        };
      };
      responses: {
        '204': SharedShape18;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.invalid_body' | 'discovery.invalid_param';
            };
          };
        };
        '401': SharedShape1;
        '413': SharedShape2;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
    delete: {
      responses: {
        '204': SharedShape18;
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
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
          content: {
            'application/json': components['schemas']['SuggestResponse'];
          };
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.q_required' | 'discovery.invalid_param';
            };
          };
        };
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
  };
  '/v1/discovery/tracks/{provider}/{externalId}/related': {
    get: {
      parameters: {
        query?: {
          limit?: number;
        };
        path: SharedShape6;
      };
      responses: SharedShape7;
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
          content: {
            'application/json': components['schemas']['UnreleasedSearchResponseDTO'];
          };
        };
        '400': SharedShape22;
        '401': SharedShape1;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape19;
      };
    };
  };
  '/v1/events': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'text/event-stream': components['schemas']['StreamFrame'];
          };
        };
        '401': SharedShape1;
        '429': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'eventstream.too_many_streams' | 'auth.throttled';
            };
          };
        };
        '500': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'eventstream.streaming_unsupported';
            };
          };
        };
        '503': SharedShape19;
      };
    };
  };
  '/v1/library/albums': {
    get: {
      parameters: SharedShape23;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListAlbumsResponse'];
          };
        };
        '400': SharedShape24;
        '401': SharedShape1;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/library/artists': {
    get: {
      parameters: SharedShape23;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListArtistsResponse'];
          };
        };
        '400': SharedShape24;
        '401': SharedShape1;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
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
        '401': SharedShape1;
        '429': SharedShape26;
        '500': SharedShape4;
        '503': SharedShape27;
      };
    };
    put: {
      requestBody: {
        content: {
          'application/json': components['schemas']['SaveQueueRequest'];
        };
      };
      responses: {
        '204': SharedShape18;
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
        '401': SharedShape1;
        '409': SharedShape28;
        '413': SharedShape2;
        '429': SharedShape26;
        '500': SharedShape4;
        '503': SharedShape27;
      };
    };
    delete: {
      responses: {
        '204': SharedShape18;
        '401': SharedShape1;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape27;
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
        '204': SharedShape18;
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
        '401': SharedShape1;
        '409': SharedShape28;
        '413': SharedShape2;
        '429': SharedShape26;
        '500': SharedShape4;
        '503': SharedShape27;
      };
    };
  };
  '/v1/playlists': {
    get: {
      parameters: SharedShape29;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListPlaylistsResponse'];
          };
        };
        '400': SharedShape24;
        '401': SharedShape1;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['CreatePlaylistRequest'];
        };
      };
      responses: {
        '200': SharedShape30;
        '201': SharedShape30;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?:
                'request.invalid_body' | 'catalog.validation_error' | 'catalog.too_many_playlists';
            };
          };
        };
        '401': SharedShape1;
        '413': SharedShape2;
        '429': SharedShape31;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/playlists/{playlistId}': {
    get: {
      parameters: SharedShape32;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['PlaylistDetailResponse'];
          };
        };
        '400': SharedShape33;
        '401': SharedShape1;
        '404': SharedShape34;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    delete: {
      parameters: SharedShape32;
      responses: SharedShape35;
    };
    patch: {
      parameters: SharedShape32;
      requestBody: {
        content: {
          'application/json': components['schemas']['RenamePlaylistRequest'];
        };
      };
      responses: {
        '200': SharedShape30;
        '400': SharedShape36;
        '401': SharedShape1;
        '404': SharedShape34;
        '413': SharedShape2;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks': {
    post: {
      parameters: SharedShape32;
      requestBody: {
        content: {
          'application/json': components['schemas']['AddTrackToPlaylistRequest'];
        };
      };
      responses: {
        '204': SharedShape18;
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
        '401': SharedShape1;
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
        '413': SharedShape2;
        '429': SharedShape31;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    delete: {
      parameters: SharedShape32;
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
        '401': SharedShape1;
        '404': SharedShape34;
        '413': SharedShape2;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks/batch': {
    post: {
      parameters: SharedShape32;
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
        '401': SharedShape1;
        '404': SharedShape34;
        '413': SharedShape2;
        '429': SharedShape31;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks/reorder': {
    patch: {
      parameters: SharedShape32;
      requestBody: {
        content: {
          'application/json': components['schemas']['ReorderTracksRequest'];
        };
      };
      responses: {
        '204': SharedShape18;
        '400': SharedShape36;
        '401': SharedShape1;
        '404': SharedShape34;
        '413': SharedShape2;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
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
      responses: SharedShape35;
    };
  };
  '/v1/public/auth-failures': {
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['AuthFailureRequest'];
        };
      };
      responses: {
        '204': SharedShape18;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'auth_failure.invalid_body';
            };
          };
        };
        '413': SharedShape2;
        '429': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.rate_limited';
            };
          };
        };
        '500': SharedShape4;
      };
    };
  };
  '/v1/telemetry/events': {
    post: {
      responses: {
        '204': SharedShape18;
        '401': SharedShape1;
        '429': SharedShape25;
        '503': SharedShape19;
      };
    };
  };
  '/v1/tracks': {
    get: {
      parameters: SharedShape23;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListTracksResponse'];
          };
        };
        '400': SharedShape24;
        '401': SharedShape1;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['CreateTrackRequest'];
        };
      };
      responses: {
        '200': SharedShape37;
        '201': SharedShape37;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'request.invalid_body' | 'catalog.validation_error' | 'catalog.library_full';
            };
          };
        };
        '401': SharedShape1;
        '413': SharedShape2;
        '429': SharedShape31;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/tracks/featured-backfill': {
    post: {
      parameters: SharedShape29;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['BackfillFeaturedResponse'];
          };
        };
        '400': SharedShape24;
        '401': SharedShape1;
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
              code?: 'catalog.backfill_cooling_down' | 'auth.throttled';
            };
          };
        };
        '500': SharedShape4;
        '503': SharedShape5;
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
        '401': SharedShape1;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/tracks/{trackId}': {
    delete: {
      parameters: SharedShape38;
      responses: {
        '204': SharedShape18;
        '400': SharedShape33;
        '401': SharedShape1;
        '404': SharedShape39;
        '429': SharedShape25;
        '500': SharedShape40;
        '503': SharedShape5;
      };
    };
  };
  '/v1/tracks/{trackId}/audio': {
    get: {
      parameters: SharedShape38;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'audio/*': string;
          };
        };
        '206': SharedShape18;
        '400': SharedShape33;
        '401': SharedShape1;
        '404': SharedShape41;
        '429': SharedShape3;
        '500': SharedShape40;
        '503': SharedShape42;
      };
    };
  };
  '/v1/tracks/{trackId}/audio/recover': {
    post: {
      parameters: SharedShape38;
      responses: {
        '202': SharedShape18;
        '400': SharedShape33;
        '401': SharedShape1;
        '404': SharedShape41;
        '429': SharedShape3;
        '500': SharedShape40;
        '503': SharedShape42;
      };
    };
  };
  '/v1/tracks/{trackId}/reacquire': {
    post: {
      parameters: SharedShape38;
      responses: {
        '202': SharedShape18;
        '400': SharedShape43;
        '401': SharedShape1;
        '404': SharedShape39;
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'acquisition.job_in_flight' | 'acquisition.reacquire_not_ready';
            };
          };
        };
        '429': SharedShape44;
        '500': SharedShape4;
        '503': SharedShape45;
      };
    };
  };
  '/v1/tracks/{trackId}/retry': {
    post: {
      parameters: SharedShape38;
      responses: {
        '202': SharedShape18;
        '400': SharedShape43;
        '401': SharedShape1;
        '404': SharedShape39;
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'acquisition.job_in_flight' | 'acquisition.retry_not_failed';
            };
          };
        };
        '429': SharedShape44;
        '500': SharedShape4;
        '503': SharedShape45;
      };
    };
  };
  '/v1/tracks/{trackId}/status': {
    get: {
      parameters: SharedShape38;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['TrackStatusResponse'];
          };
        };
        '400': SharedShape33;
        '401': SharedShape1;
        '404': SharedShape39;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/tracks/{trackId}/track-number': {
    patch: {
      parameters: SharedShape38;
      requestBody: {
        content: {
          'application/json': components['schemas']['SetTrackNumberRequest'];
        };
      };
      responses: {
        '204': SharedShape18;
        '400': SharedShape36;
        '401': SharedShape1;
        '404': SharedShape39;
        '413': SharedShape2;
        '429': SharedShape25;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
}
export interface components {
  schemas: {
    AcquisitionStage: 'search' | 'select' | 'download' | 'tag' | 'store' | 'update_track';
    AddTrackToPlaylistRequest: {
      track_id?: components['schemas']['UUID'];
    };
    AddTracksToPlaylistRequest: SharedShape46;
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
    ArtistContentResponseDTO: {
      albums: components['schemas']['ContentFetchResponseDTO'];
      top_tracks: components['schemas']['ContentFetchResponseDTO'];
    };
    ArtistGroupDTO: {
      artist: string;
      artwork_url: null | string;
      key: string;
      most_recent_added_at: string;
      track_count: number;
    };
    ArtworkPath:
      | 'none'
      | 'provider'
      | 'cache'
      | 'degraded'
      | 'pending'
      | 'name'
      | 'identity'
      | 'durable-identity';
    AudioLinkDTO: SharedShape47;
    AudioURLDTO: {
      expires_at: string;
      track_id: components['schemas']['UUID'];
      url: string;
      version: string;
    };
    AuthFailureRequest: {
      app_version?: null | string;
      reason?: null | string;
    };
    BackfillFeaturedResponse: {
      failed: number;
      next_offset: number;
      scanned: number;
      truncated: boolean;
      updated: number;
    };
    CacheDTO: {
      fetched_at: null | string;
      hit: boolean;
    };
    CatalogSourceRequest: {
      external_id?: string;
      provider?: string;
    };
    CollapsedArtistDTO: {
      extras: components['schemas']['ExtrasDTO'];
      image_url?: string;
      sources: components['schemas']['ProviderLink'][];
      subtitle: string;
      title: string;
    };
    ContentFetchResponseDTO: {
      code?: string;
      items: components['schemas']['SearchResultDTO'][];
      partial: boolean;
      provider_name: string;
      status: string;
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
    DeezerEnrichmentResponseDTO: {
      bpm: number;
      degraded: boolean;
      explicit: boolean;
      featured_artists?: components['schemas']['SearchFeaturedArtistDTO'][];
      gain: number;
      genres: string[];
      has_content: boolean;
      label: string;
      record_type: string;
      upc: string;
    };
    DiscoveryEventRequest: {
      client_occurred_at?: string;
      correlation_id?: string;
      event_id?: string;
      payload?: null | components['schemas']['EventPayloadDTO'];
      query_norm?: string;
      search_id?: string;
      type?: string;
    };
    DiscoverySearchResponse: {
      cache: components['schemas']['CacheDTO'];
      corrected_query?: string;
      exploration?: boolean;
      has_more: boolean;
      offset: number;
      original_query?: string;
      partial: boolean;
      providers: components['schemas']['ProviderStatusDTO'][];
      query: string;
      query_norm: string;
      related?: components['schemas']['RelatedGroupDTO'][];
      results: components['schemas']['SearchResultDTO'][];
      search_id: string;
      sections: components['schemas']['ResultSectionDTO'][];
      top_result?: components['schemas']['SearchResultDTO'];
      total: number;
    };
    EnrichmentResponseDTO: {
      artwork_url: string;
      degraded: boolean;
      external_ids: Record<string, string> | null;
      genres: string[];
      has_content: boolean;
      mbid: string;
      primary_type: string;
      rating: number;
      rating_votes: number;
      secondary_types: string[];
      year: number;
    };
    EventPayloadDTO: Record<string, unknown>;
    ExtrasDTO: {
      album?: string;
      apple_digital_master?: boolean;
      area?: string;
      artist_type?: string;
      artwork_path?: components['schemas']['ArtworkPath'];
      bio?: string;
      collapsed_artists?: components['schemas']['CollapsedArtistDTO'][];
      composer?: string;
      copyright?: string;
      disambiguation?: string;
      disc_number?: number;
      duration?: number;
      explicit?: null | boolean;
      featured_artists?: components['schemas']['SearchFeaturedArtistDTO'][];
      genre?: string;
      genre_id?: number;
      has_lyrics?: boolean;
      isrc?: string;
      likes_count?: number;
      mb_tags?: string;
      mbid?: string;
      nb_fan?: number;
      owned_acquisition_status?: string;
      owned_track_id?: string;
      playback_count?: number;
      preview_url?: string;
      rank?: number;
      record_label?: string;
      record_type?: components['schemas']['RecordType'];
      release_date?: string;
      reposts_count?: number;
      resolution_tier?: string;
      secondary_types?: string;
      source?: string;
      top_pick?: boolean;
      track_count?: number;
      track_number?: number;
      upc?: string;
      year?: number;
    };
    FavoriteDTO: {
      image_url?: string;
      key: string;
      kind: string;
      subtitle?: string;
      title: string;
    };
    FavoriteRequest: {
      image_url?: string;
      kind?: string;
      subtitle?: string;
      title?: string;
    };
    FavoritesResponse: {
      items: components['schemas']['FavoriteDTO'][];
      total: number;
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
    LyricsResponseDTO: {
      copyright: string;
      degraded: boolean;
      plain: string;
      synced_lines: components['schemas']['SyncedLineDTO'][];
      writers: string[];
    };
    PlaylistCreated: SharedShape48;
    PlaylistCreatedFrame: {
      data: components['schemas']['PlaylistCreated'];
      event: 'playlist_created';
      id: string;
    };
    PlaylistDeleted: {
      playlist_id: string;
    };
    PlaylistDeletedFrame: {
      data: components['schemas']['PlaylistDeleted'];
      event: 'playlist_deleted';
      id: string;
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
    PlaylistRenamed: SharedShape48;
    PlaylistRenamedFrame: {
      data: components['schemas']['PlaylistRenamed'];
      event: 'playlist_renamed';
      id: string;
    };
    PlaylistReordered: SharedShape49;
    PlaylistReorderedFrame: {
      data: components['schemas']['PlaylistReordered'];
      event: 'playlist_reordered';
      id: string;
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
    ProviderLink: {
      ExternalID: string;
      Provider: number;
      URL: string;
    };
    ProviderStatusDTO: {
      latency_ms: number;
      provider: string;
      result_count: number;
      status: string;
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
    RecordSearchHistoryRequest: {
      query?: string;
    };
    RecordType: '' | 'album' | 'single' | 'ep' | 'compilation';
    RelatedGroupDTO: {
      items: components['schemas']['SearchResultDTO'][];
      related_to: string;
      relationship: string;
    };
    RemoveTracksFromPlaylistRequest: SharedShape46;
    RemoveTracksFromPlaylistResponse: {
      removed: number;
    };
    RenamePlaylistRequest: {
      name?: string;
    };
    ReorderTracksRequest: SharedShape46;
    ResolveAudioURLsRequest: {
      track_ids?: string[];
    };
    ResolveAudioURLsResponse: {
      prefetch_enabled: boolean;
      urls: components['schemas']['AudioURLDTO'][];
    };
    ResultSectionDTO: {
      has_more: boolean;
      items: components['schemas']['SearchResultDTO'][];
      kind: string;
    };
    ResyncData: Record<string, never>;
    ResyncFrame: {
      data: components['schemas']['ResyncData'];
      event: 'resync';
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
    SearchFeaturedArtistDTO: {
      deezer_id?: number;
      mbid?: string;
      name: string;
      role: string;
    };
    SearchHistoryItemDTO: {
      executed_at: string;
      query: string;
      query_norm: string;
    };
    SearchHistoryResponse: {
      items: components['schemas']['SearchHistoryItemDTO'][];
      total: number;
    };
    SearchResultDTO: {
      artwork_source?: string;
      confidence: string;
      extras: components['schemas']['ExtrasDTO'];
      favorite_key: string;
      image_url?: string;
      kind: string;
      result_signature: string;
      sources: components['schemas']['SourceRefDTO'][];
      subtitle?: string;
      title: string;
    };
    SetTrackNumberRequest: {
      track_number?: number;
    };
    SourceRefDTO: SharedShape47;
    StreamFrame:
      | components['schemas']['TrackAddedToLibraryFrame']
      | components['schemas']['TrackDeletedFrame']
      | components['schemas']['TrackAcquisitionStartedFrame']
      | components['schemas']['TrackAcquisitionProgressFrame']
      | components['schemas']['TrackAcquisitionCompletedFrame']
      | components['schemas']['TrackAcquisitionFailedFrame']
      | components['schemas']['TrackReplaceFailedFrame']
      | components['schemas']['TrackAddedToPlaylistFrame']
      | components['schemas']['TracksAddedToPlaylistFrame']
      | components['schemas']['TrackRemovedFromPlaylistFrame']
      | components['schemas']['TracksRemovedFromPlaylistFrame']
      | components['schemas']['PlaylistCreatedFrame']
      | components['schemas']['PlaylistDeletedFrame']
      | components['schemas']['PlaylistRenamedFrame']
      | components['schemas']['PlaylistReorderedFrame']
      | components['schemas']['ResyncFrame'];
    SuggestResponse: {
      suggestions: components['schemas']['SuggestionDTO'][];
    };
    SuggestionDTO: {
      kind: string;
      popularity: number;
      text: string;
    };
    SyncedLineDTO: {
      duration: number;
      line: string;
      milliseconds: number;
      timecode: string;
    };
    TrackAcquisitionCompleted: {
      audio_ref: string;
      track_id: string;
    };
    TrackAcquisitionCompletedFrame: {
      data: components['schemas']['TrackAcquisitionCompleted'];
      event: 'track_acquisition_completed';
      id: string;
    };
    TrackAcquisitionFailed: SharedShape50;
    TrackAcquisitionFailedFrame: {
      data: components['schemas']['TrackAcquisitionFailed'];
      event: 'track_acquisition_failed';
      id: string;
    };
    TrackAcquisitionProgress: {
      artist: string;
      stage: components['schemas']['AcquisitionStage'];
      title: string;
      track_id: string;
    };
    TrackAcquisitionProgressFrame: {
      data: components['schemas']['TrackAcquisitionProgress'];
      event: 'track_acquisition_progress';
      id: string;
    };
    TrackAcquisitionStarted: {
      artist: string;
      title: string;
      track_id: string;
    };
    TrackAcquisitionStartedFrame: {
      data: components['schemas']['TrackAcquisitionStarted'];
      event: 'track_acquisition_started';
      id: string;
    };
    TrackAddedToLibraryData: components['schemas']['TrackDTO'] & {
      track_id: string;
    };
    TrackAddedToLibraryFrame: {
      data: components['schemas']['TrackAddedToLibraryData'];
      event: 'track_added_to_library';
      id: string;
    };
    TrackAddedToPlaylist: SharedShape51;
    TrackAddedToPlaylistFrame: {
      data: components['schemas']['TrackAddedToPlaylist'];
      event: 'track_added_to_playlist';
      id: string;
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
    TrackDeleted: {
      track_id: string;
    };
    TrackDeletedFrame: {
      data: components['schemas']['TrackDeleted'];
      event: 'track_deleted';
      id: string;
    };
    TrackRemovedFromPlaylist: SharedShape51;
    TrackRemovedFromPlaylistFrame: {
      data: components['schemas']['TrackRemovedFromPlaylist'];
      event: 'track_removed_from_playlist';
      id: string;
    };
    TrackReplaceFailed: SharedShape50;
    TrackReplaceFailedFrame: {
      data: components['schemas']['TrackReplaceFailed'];
      event: 'track_replace_failed';
      id: string;
    };
    TrackStatusResponse: {
      acquisition_status: string;
      failure_reason?: null | string;
      id: components['schemas']['UUID'];
    };
    TracksAddedToPlaylist: SharedShape49;
    TracksAddedToPlaylistFrame: {
      data: components['schemas']['TracksAddedToPlaylist'];
      event: 'tracks_added_to_playlist';
      id: string;
    };
    TracksRemovedFromPlaylist: SharedShape49;
    TracksRemovedFromPlaylistFrame: {
      data: components['schemas']['TracksRemovedFromPlaylist'];
      event: 'tracks_removed_from_playlist';
      id: string;
    };
    UUID: string;
    UnreleasedArtistDTO: {
      external_id: string;
      name: string;
      provider: string;
    };
    UnreleasedItemDTO: {
      audio_links: components['schemas']['AudioLinkDTO'][];
      best_version_title: string;
      cover_url: null | string;
      extras: components['schemas']['ExtrasDTO'];
      genius_id: null | number;
      genius_url: null | string;
      has_media: null | boolean;
      off_streaming: boolean;
      open_host?: null | string;
      open_url?: null | string;
      quality: null | string;
      quality_rank: number;
      release_date: null | string;
      title: string;
      tracker_key: null | string;
      versions?: components['schemas']['UnreleasedVersionDTO'][];
    };
    UnreleasedResponseDTO: {
      items: components['schemas']['UnreleasedItemDTO'][];
      pending: boolean;
    };
    UnreleasedSearchItemDTO: components['schemas']['UnreleasedItemDTO'] & {
      artist: components['schemas']['UnreleasedArtistDTO'];
    };
    UnreleasedSearchResponseDTO: {
      items: components['schemas']['UnreleasedSearchItemDTO'][];
    };
    UnreleasedVersionDTO: {
      audio_links?: components['schemas']['AudioLinkDTO'][];
      extras: components['schemas']['ExtrasDTO'];
      label?: string;
      open_host?: string;
      open_url?: string;
      quality?: string;
      title: string;
    };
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
      code?:
        | 'auth.token_missing'
        | 'auth.token_malformed'
        | 'auth.token_invalid'
        | 'auth.token_signature_invalid'
        | 'auth.token_expired'
        | 'auth.token_revoked'
        | 'auth.token_claim_missing_exp'
        | 'auth.token_claim_invalid_iss'
        | 'auth.token_claim_invalid_aud'
        | 'auth.token_claim_invalid_sub'
        | 'auth.token_claim_invalid_iat';
    };
  };
};
type SharedShape2 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.too_large';
    };
  };
};
type SharedShape3 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.audio_rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape4 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'internal';
    };
  };
};
type SharedShape5 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.temporarily_unavailable' | 'auth.unavailable';
    };
  };
};
type SharedShape6 = {
  provider: string;
  externalId: string;
};
type SharedShape8 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.invalid_provider' | 'discovery.invalid_param';
    };
  };
};
type SharedShape9 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.content_unserved';
    };
  };
};
type SharedShape10 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape11 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.provider_error';
    };
  };
};
type SharedShape12 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?:
        'discovery.provider_rate_limited' | 'discovery.provider_circuit_open' | 'auth.unavailable';
    };
  };
};
type SharedShape13 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.provider_timeout';
    };
  };
};
type SharedShape7 = {
  '200': {
    headers: Record<string, unknown>;
    content: {
      'application/json': components['schemas']['ContentFetchResponseDTO'];
    };
  };
  '400': SharedShape8;
  '401': SharedShape1;
  '404': SharedShape9;
  '429': SharedShape10;
  '500': SharedShape4;
  '502': SharedShape11;
  '503': SharedShape12;
  '504': SharedShape13;
};
type SharedShape14 = {
  get: {
    parameters: {
      query?: {
        ids?: string;
        limit?: number;
      };
      path: SharedShape6;
    };
    responses: SharedShape7;
  };
};
type SharedShape15 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.invalid_kind' | 'discovery.invalid_param';
    };
  };
};
type SharedShape16 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'enrichment_unavailable' | 'auth.unavailable';
    };
  };
};
type SharedShape17 = {
  query: {
    kind: string;
    subtitle?: string;
    title: string;
  };
};
type SharedShape18 = {
  headers: Record<string, unknown>;
};
type SharedShape19 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'auth.unavailable';
    };
  };
};
type SharedShape20 = {
  content: {
    'application/json': components['schemas']['FavoriteRequest'];
  };
};
type SharedShape21 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?:
        | 'discovery.invalid_body'
        | 'discovery.invalid_kind'
        | 'discovery.invalid_param'
        | 'discovery.invalid_favorite';
    };
  };
};
type SharedShape22 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.invalid_param';
    };
  };
};
type SharedShape23 = {
  query?: {
    limit?: number;
    offset?: number;
    q?: string;
    sort?: string;
  };
};
type SharedShape24 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.validation_error';
    };
  };
};
type SharedShape25 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'auth.throttled';
    };
  };
};
type SharedShape26 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape27 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.unavailable' | 'auth.unavailable';
    };
  };
};
type SharedShape28 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
    };
  };
};
type SharedShape29 = {
  query?: {
    limit?: number;
    offset?: number;
  };
};
type SharedShape30 = {
  headers: Record<string, unknown>;
  content: {
    'application/json': components['schemas']['PlaylistResponse'];
  };
};
type SharedShape31 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.write_rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape32 = {
  path: {
    playlistId: string;
  };
};
type SharedShape33 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.invalid_id';
    };
  };
};
type SharedShape34 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.playlist_not_found';
    };
  };
};
type SharedShape35 = {
  '204': SharedShape18;
  '400': SharedShape33;
  '401': SharedShape1;
  '404': SharedShape34;
  '429': SharedShape25;
  '500': SharedShape4;
  '503': SharedShape5;
};
type SharedShape36 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.invalid_id' | 'request.invalid_body' | 'catalog.validation_error';
    };
  };
};
type SharedShape37 = {
  headers: Record<string, unknown>;
  content: {
    'application/json': components['schemas']['TrackDTO'];
  };
};
type SharedShape38 = {
  path: {
    trackId: string;
  };
};
type SharedShape39 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.track_not_found';
    };
  };
};
type SharedShape40 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'internal' | 'catalog.audio_orphaned';
    };
  };
};
type SharedShape41 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.track_not_found' | 'catalog.audio_not_available';
    };
  };
};
type SharedShape42 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?:
        | 'catalog.temporarily_unavailable'
        | 'catalog.audio_temporarily_unavailable'
        | 'auth.unavailable';
    };
  };
};
type SharedShape43 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.invalid_track_id';
    };
  };
};
type SharedShape44 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'acquisition.cooldown_active' | 'auth.throttled';
    };
  };
};
type SharedShape45 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'acquisition.shutting_down' | 'acquisition.paused' | 'auth.unavailable';
    };
  };
};
type SharedShape46 = {
  track_ids?: components['schemas']['UUID'][];
};
type SharedShape47 = {
  external_id: string;
  provider: string;
  url: string;
};
type SharedShape48 = {
  name: string;
  playlist_id: string;
};
type SharedShape49 = {
  playlist_id: string;
  track_ids: string[];
};
type SharedShape50 = {
  reason: string;
  track_id: string;
};
type SharedShape51 = {
  playlist_id: string;
  track_id: string;
};
