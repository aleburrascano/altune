import type { ApiErrorCode } from '@shared/failure';
export interface paths {
  '/observe/acquisition': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['AcquisitionStatusDTO'];
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/observe/eval': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['EvalStatusDTO'];
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/observe/events/stream': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'text/event-stream': components['schemas']['TapEventDTO'];
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape6;
        '500': SharedShape7;
        '503': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'observe.event_feed_unavailable' | 'auth.unavailable';
            };
          };
        };
      };
    };
  };
  '/observe/health': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['HealthResponse'];
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/observe/logs/stream': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'text/event-stream': components['schemas']['CapturedRecord'];
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape6;
        '500': SharedShape7;
        '503': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'observe.stream_unavailable' | 'auth.unavailable';
            };
          };
        };
      };
    };
  };
  '/observe/metrics/live': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['LiveMetricsResponse'];
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/observe/postgres': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['PostgresHealthResponse'];
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/observe/quality/discography': {
    get: {
      parameters: {
        query?: {
          by?: 'artist' | 'provider' | 'contamination_band';
          window_days?: number;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['DiscographyQualityResponse'];
          };
        };
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'observe.invalid_group_by' | 'observe.invalid_window_days';
            };
          };
        };
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
        '504': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'observe.discography_quality_timeout';
            };
          };
        };
      };
    };
  };
  '/observe/slis/client': {
    get: {
      parameters: {
        query: {
          since_ms: number;
          until_ms?: number;
        };
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ClientSLIResponse'];
          };
        };
        '400': SharedShape8;
        '401': SharedShape1;
        '403': SharedShape2;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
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
        '413': SharedShape9;
        '429': SharedShape10;
        '500': SharedShape4;
        '503': SharedShape11;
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
        path: SharedShape12;
      };
      responses: SharedShape13;
    };
  };
  '/v1/discovery/artists/{provider}/{externalId}/albums': SharedShape20;
  '/v1/discovery/artists/{provider}/{externalId}/content': {
    get: {
      parameters: {
        query?: {
          albums_limit?: number;
          ids?: string;
          tracks_limit?: number;
        };
        path: SharedShape12;
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ArtistContentResponseDTO'];
          };
        };
        '400': SharedShape14;
        '401': SharedShape1;
        '404': SharedShape15;
        '429': SharedShape16;
        '500': SharedShape4;
        '502': SharedShape17;
        '503': SharedShape18;
        '504': SharedShape19;
      };
    };
  };
  '/v1/discovery/artists/{provider}/{externalId}/top-tracks': SharedShape20;
  '/v1/discovery/artists/{provider}/{externalId}/unreleased': {
    get: {
      parameters: {
        query?: {
          ids?: string;
          name?: string;
        };
        path: SharedShape12;
      };
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['UnreleasedResponseDTO'];
          };
        };
        '400': SharedShape14;
        '401': SharedShape1;
        '404': SharedShape15;
        '429': SharedShape16;
        '500': SharedShape4;
        '502': SharedShape17;
        '503': SharedShape18;
        '504': SharedShape19;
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
        '400': SharedShape21;
        '401': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape22;
      };
    };
  };
  '/v1/discovery/enrichment/deezer': {
    get: {
      parameters: SharedShape23;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['DeezerEnrichmentResponseDTO'];
          };
        };
        '400': SharedShape21;
        '401': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape22;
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
      responses: SharedShape24;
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
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    put: {
      requestBody: SharedShape26;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['FavoriteDTO'];
          };
        };
        '400': SharedShape27;
        '401': SharedShape1;
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.favorites_full';
            };
          };
        };
        '413': SharedShape9;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    delete: {
      requestBody: SharedShape26;
      responses: {
        '204': SharedShape25;
        '400': SharedShape27;
        '401': SharedShape1;
        '413': SharedShape9;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/discovery/lyrics': {
    get: {
      parameters: SharedShape23;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['LyricsResponseDTO'];
          };
        };
        '400': SharedShape21;
        '401': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape22;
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
        '429': SharedShape16;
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
        '400': SharedShape8;
        '401': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['RecordSearchHistoryRequest'];
        };
      };
      responses: {
        '204': SharedShape25;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'discovery.invalid_body' | 'discovery.invalid_param';
            };
          };
        };
        '401': SharedShape1;
        '413': SharedShape9;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
    delete: {
      responses: {
        '204': SharedShape25;
        '401': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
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
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
      };
    };
  };
  '/v1/discovery/tracks/{provider}/{externalId}/related': {
    get: {
      parameters: {
        query?: {
          limit?: number;
        };
        path: SharedShape12;
      };
      responses: SharedShape13;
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
        '400': SharedShape8;
        '401': SharedShape1;
        '429': SharedShape16;
        '500': SharedShape4;
        '503': SharedShape5;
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
        '503': SharedShape5;
      };
    };
  };
  '/v1/library/albums': {
    get: {
      parameters: SharedShape28;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListAlbumsResponse'];
          };
        };
        '400': SharedShape29;
        '401': SharedShape1;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/library/artists': {
    get: {
      parameters: SharedShape28;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListArtistsResponse'];
          };
        };
        '400': SharedShape29;
        '401': SharedShape1;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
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
        '429': SharedShape30;
        '500': SharedShape4;
        '503': SharedShape31;
      };
    };
    put: {
      requestBody: {
        content: {
          'application/json': components['schemas']['SaveQueueRequest'];
        };
      };
      responses: {
        '204': SharedShape25;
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
        '409': SharedShape32;
        '413': SharedShape9;
        '429': SharedShape30;
        '500': SharedShape4;
        '503': SharedShape31;
      };
    };
    delete: {
      responses: {
        '204': SharedShape25;
        '401': SharedShape1;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape31;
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
        '204': SharedShape25;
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
        '409': SharedShape32;
        '413': SharedShape9;
        '429': SharedShape30;
        '500': SharedShape4;
        '503': SharedShape31;
      };
    };
  };
  '/v1/playlists': {
    get: {
      parameters: SharedShape33;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListPlaylistsResponse'];
          };
        };
        '400': SharedShape29;
        '401': SharedShape1;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['CreatePlaylistRequest'];
        };
      };
      responses: {
        '200': SharedShape34;
        '201': SharedShape34;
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
        '413': SharedShape9;
        '429': SharedShape35;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/playlists/{playlistId}': {
    get: {
      parameters: SharedShape36;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['PlaylistDetailResponse'];
          };
        };
        '400': SharedShape37;
        '401': SharedShape1;
        '404': SharedShape38;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
    delete: {
      parameters: SharedShape36;
      responses: SharedShape39;
    };
    patch: {
      parameters: SharedShape36;
      requestBody: {
        content: {
          'application/json': components['schemas']['RenamePlaylistRequest'];
        };
      };
      responses: {
        '200': SharedShape34;
        '400': SharedShape40;
        '401': SharedShape1;
        '404': SharedShape38;
        '413': SharedShape9;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks': {
    post: {
      parameters: SharedShape36;
      requestBody: {
        content: {
          'application/json': components['schemas']['AddTrackToPlaylistRequest'];
        };
      };
      responses: {
        '204': SharedShape25;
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
        '413': SharedShape9;
        '429': SharedShape35;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
    delete: {
      parameters: SharedShape36;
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
        '404': SharedShape38;
        '413': SharedShape9;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks/batch': {
    post: {
      parameters: SharedShape36;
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
        '404': SharedShape38;
        '413': SharedShape9;
        '429': SharedShape35;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/playlists/{playlistId}/tracks/reorder': {
    patch: {
      parameters: SharedShape36;
      requestBody: {
        content: {
          'application/json': components['schemas']['ReorderTracksRequest'];
        };
      };
      responses: {
        '204': SharedShape25;
        '400': SharedShape40;
        '401': SharedShape1;
        '404': SharedShape38;
        '413': SharedShape9;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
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
      responses: SharedShape39;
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
        '204': SharedShape25;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'auth_failure.invalid_body';
            };
          };
        };
        '413': SharedShape9;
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
      requestBody: {
        content: {
          'application/json': components['schemas']['ClientEventRequest'];
        };
      };
      responses: SharedShape24;
    };
  };
  '/v1/tracks': {
    get: {
      parameters: SharedShape28;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['ListTracksResponse'];
          };
        };
        '400': SharedShape29;
        '401': SharedShape1;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
    post: {
      requestBody: {
        content: {
          'application/json': components['schemas']['CreateTrackRequest'];
        };
      };
      responses: {
        '200': SharedShape41;
        '201': SharedShape41;
        '400': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'request.invalid_body' | 'catalog.validation_error' | 'catalog.library_full';
            };
          };
        };
        '401': SharedShape1;
        '413': SharedShape9;
        '429': SharedShape35;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/tracks/featured-backfill': {
    post: {
      parameters: SharedShape33;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['BackfillFeaturedResponse'];
          };
        };
        '400': SharedShape29;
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
        '503': SharedShape11;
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
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/tracks/{trackId}': {
    delete: {
      parameters: SharedShape42;
      responses: {
        '204': SharedShape25;
        '400': SharedShape37;
        '401': SharedShape1;
        '404': SharedShape43;
        '429': SharedShape3;
        '500': SharedShape44;
        '503': SharedShape11;
      };
    };
  };
  '/v1/tracks/{trackId}/audio': {
    get: {
      parameters: SharedShape42;
      responses: {
        '200': SharedShape45;
        '206': SharedShape45;
        '400': SharedShape37;
        '401': SharedShape1;
        '404': SharedShape46;
        '429': SharedShape10;
        '500': SharedShape44;
        '503': SharedShape47;
      };
    };
  };
  '/v1/tracks/{trackId}/audio/recover': {
    post: {
      parameters: SharedShape42;
      responses: {
        '202': SharedShape25;
        '400': SharedShape37;
        '401': SharedShape1;
        '404': SharedShape46;
        '429': SharedShape10;
        '500': SharedShape44;
        '503': SharedShape47;
      };
    };
  };
  '/v1/tracks/{trackId}/reacquire': {
    post: {
      parameters: SharedShape42;
      responses: {
        '202': SharedShape25;
        '400': SharedShape48;
        '401': SharedShape1;
        '404': SharedShape43;
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'acquisition.job_in_flight' | 'acquisition.reacquire_not_ready';
            };
          };
        };
        '429': SharedShape49;
        '500': SharedShape4;
        '503': SharedShape50;
      };
    };
  };
  '/v1/tracks/{trackId}/retry': {
    post: {
      parameters: SharedShape42;
      responses: {
        '202': SharedShape25;
        '400': SharedShape48;
        '401': SharedShape1;
        '404': SharedShape43;
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'acquisition.job_in_flight' | 'acquisition.retry_not_failed';
            };
          };
        };
        '429': SharedShape49;
        '500': SharedShape4;
        '503': SharedShape50;
      };
    };
  };
  '/v1/tracks/{trackId}/status': {
    get: {
      parameters: SharedShape42;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['TrackStatusResponse'];
          };
        };
        '400': SharedShape37;
        '401': SharedShape1;
        '404': SharedShape43;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
  '/v1/tracks/{trackId}/track-number': {
    patch: {
      parameters: SharedShape42;
      requestBody: {
        content: {
          'application/json': components['schemas']['SetTrackNumberRequest'];
        };
      };
      responses: {
        '204': SharedShape25;
        '400': SharedShape40;
        '401': SharedShape1;
        '404': SharedShape43;
        '413': SharedShape9;
        '429': SharedShape3;
        '500': SharedShape4;
        '503': SharedShape11;
      };
    };
  };
}
export interface components {
  schemas: {
    AcquisitionJobDTO: {
      album?: string;
      artist?: string;
      elapsed_ms: number;
      provenance?: string;
      reason?: string;
      scheduled_at: string;
      source?: string;
      source_url?: string;
      stage?: string;
      state: string;
      title?: string;
      track_id: string;
    };
    AcquisitionStage: 'search' | 'select' | 'download' | 'tag' | 'store' | 'update_track';
    AcquisitionStatusDTO: {
      failed: number;
      in_flight: number;
      jobs: components['schemas']['AcquisitionJobDTO'][];
      oldest_pending_age_ms: number;
      paused: boolean;
      queue_capacity: number;
      queue_depth: number;
      queue_depth_known: boolean;
      recent: components['schemas']['AcquisitionJobDTO'][];
      rejected: number;
      succeeded: number;
      verification: components['schemas']['AcquisitionToolsDTO'];
    };
    AcquisitionToolsDTO: {
      ffmpeg: boolean;
      ffprobe: boolean;
      fpcalc: boolean;
      yt_dlp: boolean;
    };
    AddTrackToPlaylistRequest: {
      track_id?: components['schemas']['UUID'];
    };
    AddTracksToPlaylistRequest: SharedShape51;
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
    AudioLinkDTO: SharedShape52;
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
    BucketCountStats: {
      count: number;
      le_ms: string;
    };
    CacheDTO: {
      fetched_at: null | string;
      hit: boolean;
    };
    CapturedRecord: {
      attrs?: Record<string, string>;
      level: string;
      msg: string;
      time: string;
    };
    CatalogSourceRequest: {
      external_id?: string;
      provider?: string;
    };
    ClientEventPayload: Record<string, unknown>;
    ClientEventRequest: {
      client_occurred_at?: string;
      correlation_id?: string;
      event_id?: string;
      payload?: null | components['schemas']['ClientEventPayload'];
      query_norm?: string;
      search_id?: string;
      type?: components['schemas']['ClientEventType'];
    };
    ClientEventType:
      | 'playback_health'
      | 'detail_health'
      | 'acquisition_ui'
      | 'client_error'
      | 'user_action'
      | 'failure_shown'
      | 'sse_reconnect'
      | 'outbox_flush_failed'
      | 'download_failed'
      | 'screen_view'
      | 'play_start';
    ClientSLIResponse: {
      auth_failed: number;
      play_attempt: number;
      play_ok: number;
      signin_ok: number;
      since_ms: number;
      until_ms: number;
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
    DependencyDetailDTO: {
      auth_error?: string;
      auth_latency_ms: number;
      checked_at: string;
      db_error?: string;
      db_latency_ms: number;
      redis_error?: string;
      redis_latency_ms: number;
    };
    DiscographyCaseDTO: {
      artist: string;
      artist_ref: string;
      last_seen: string;
      provider_counts: Record<string, number> | null;
      releases: number;
      single_provider: number;
      single_provider_no_id: number;
    };
    DiscographyQualityResponse: {
      cases: components['schemas']['DiscographyCaseDTO'][];
      group_by: string;
      last_sample_at: string;
      suspect_rate: number;
      window_days: number;
    };
    DiscoveryEventRequest: {
      client_occurred_at?: string;
      correlation_id?: string;
      event_id?: string;
      payload?: null | components['schemas']['EventPayloadDTO'];
      query_norm?: string;
      search_id?: string;
      type?: components['schemas']['EventTypeName'];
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
    ErrorCodeKinds: {
      'acquisition.cooldown_active': 'rate_limited';
      'acquisition.job_in_flight': 'conflict';
      'acquisition.paused': 'unavailable';
      'acquisition.reacquire_not_ready': 'conflict';
      'acquisition.retry_not_failed': 'conflict';
      'acquisition.shutting_down': 'unavailable';
      'auth.throttled': 'rate_limited';
      'auth.token_claim_invalid_aud': 'unauthenticated';
      'auth.token_claim_invalid_iat': 'unauthenticated';
      'auth.token_claim_invalid_iss': 'unauthenticated';
      'auth.token_claim_invalid_sub': 'unauthenticated';
      'auth.token_claim_missing_exp': 'unauthenticated';
      'auth.token_expired': 'unauthenticated';
      'auth.token_invalid': 'unauthenticated';
      'auth.token_malformed': 'unauthenticated';
      'auth.token_missing': 'unauthenticated';
      'auth.token_revoked': 'unauthenticated';
      'auth.token_signature_invalid': 'unauthenticated';
      'auth.unavailable': 'unavailable';
      'auth_failure.invalid_body': 'invalid';
      'catalog.audio_not_available': 'not_found';
      'catalog.audio_orphaned': 'internal';
      'catalog.audio_rate_limited': 'rate_limited';
      'catalog.audio_temporarily_unavailable': 'unavailable';
      'catalog.backfill_cooling_down': 'rate_limited';
      'catalog.backfill_in_progress': 'conflict';
      'catalog.batch_too_large': 'invalid';
      'catalog.featured_artist_key_required': 'invalid';
      'catalog.invalid_deezer_id': 'invalid';
      'catalog.invalid_track_id': 'invalid';
      'catalog.library_full': 'invalid';
      'catalog.playlist_full': 'invalid';
      'catalog.playlist_not_found': 'not_found';
      'catalog.temporarily_unavailable': 'unavailable';
      'catalog.too_many_playlists': 'invalid';
      'catalog.track_already_in_playlist': 'conflict';
      'catalog.track_ids_required': 'invalid';
      'catalog.track_not_found': 'not_found';
      'catalog.validation_error': 'invalid';
      'catalog.write_rate_limited': 'rate_limited';
      'discovery.all_providers_failed': 'unavailable';
      'discovery.content_unserved': 'not_found';
      'discovery.favorites_full': 'conflict';
      'discovery.invalid_body': 'invalid';
      'discovery.invalid_event': 'invalid';
      'discovery.invalid_event_type': 'invalid';
      'discovery.invalid_favorite': 'invalid';
      'discovery.invalid_kind': 'invalid';
      'discovery.invalid_param': 'invalid';
      'discovery.invalid_provider': 'invalid';
      'discovery.provider_circuit_open': 'unavailable';
      'discovery.provider_error': 'upstream_failed';
      'discovery.provider_rate_limited': 'unavailable';
      'discovery.provider_timeout': 'timeout';
      'discovery.q_required': 'invalid';
      'discovery.rate_limited': 'rate_limited';
      enrichment_unavailable: 'unavailable';
      'eventstream.streaming_unsupported': 'internal';
      'eventstream.too_many_streams': 'rate_limited';
      internal: 'internal';
      'observe.discography_quality_timeout': 'timeout';
      'observe.event_feed_unavailable': 'unavailable';
      'observe.invalid_group_by': 'invalid';
      'observe.invalid_window_days': 'invalid';
      'observe.principal_required': 'forbidden';
      'observe.stream_subscriber_limit': 'rate_limited';
      'observe.stream_unavailable': 'unavailable';
      'observe.streaming_unsupported': 'internal';
      'playback.current_idx_out_of_range': 'invalid';
      'playback.current_track_id_missing': 'invalid';
      'playback.malformed_track_id': 'invalid';
      'playback.natural_order_mismatch': 'invalid';
      'playback.position_ms_negative': 'invalid';
      'playback.queue_position_mismatch': 'conflict';
      'playback.queue_too_long': 'invalid';
      'playback.rate_limited': 'rate_limited';
      'playback.stale_queue_write': 'conflict';
      'playback.string_contains_nul': 'invalid';
      'playback.string_too_long': 'invalid';
      'playback.unavailable': 'unavailable';
      'playback.unknown_repeat_mode': 'invalid';
      'playback.unknown_source_kind': 'invalid';
      'playback.unrecognized_source_id': 'invalid';
      'request.invalid_body': 'invalid';
      'request.invalid_id': 'invalid';
      'request.timeout': 'timeout';
      'request.too_large': 'too_large';
    };
    EvalQueryDTO: {
      expect: string;
      passed: boolean;
      position: number;
      query: string;
    };
    EvalStatusDTO: {
      baseline?: null | number;
      enabled: boolean;
      error?: string;
      errored?: number;
      last_run?: null | string;
      paused: boolean;
      queries?: components['schemas']['EvalQueryDTO'][];
      score?: null | number;
      state: string;
    };
    EventPayloadDTO: {
      dwell_ms?: number;
      result_signature?: string;
      session_id?: string;
      tail_noise_top5?: number;
      zero_result?: boolean;
    } & Record<string, unknown>;
    EventTypeName:
      | 'acquisition_ui'
      | 'client_error'
      | 'completed'
      | 'detail_health'
      | 'download_failed'
      | 'failure_shown'
      | 'library_add'
      | 'outbox_flush_failed'
      | 'play'
      | 'play_start'
      | 'playback_health'
      | 'result_clicked'
      | 'results_shown'
      | 'screen_view'
      | 'search_degraded'
      | 'search_failed'
      | 'skip'
      | 'sse_reconnect'
      | 'user_action'
      | 'wrong_album';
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
    HealthResponse: {
      auth: string;
      db: string;
      detail: components['schemas']['DependencyDetailDTO'];
      goroutines: number;
      heap_mb: number;
      redis: string;
    };
    LatencyStats: {
      routes: Record<string, components['schemas']['RouteLatencyStats']> | null;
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
    LiveMetricsResponse: {
      latency: components['schemas']['LatencyStats'];
      providers: Record<string, components['schemas']['ProviderOutcomesDTO']> | null;
    };
    LyricsResponseDTO: {
      copyright: string;
      degraded: boolean;
      plain: string;
      synced_lines: components['schemas']['SyncedLineDTO'][];
      writers: string[];
    };
    PlaylistCreated: SharedShape53;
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
    PlaylistRenamed: SharedShape53;
    PlaylistRenamedFrame: {
      data: components['schemas']['PlaylistRenamed'];
      event: 'playlist_renamed';
      id: string;
    };
    PlaylistReordered: SharedShape54;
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
    PostgresHealthResponse: {
      archive_ready: number;
      archiver_failing: boolean;
      breaches: string[];
      checked_at_ms: number;
      enabled: boolean;
      limits: components['schemas']['PostgresLimitsDTO'];
      wal_bytes: number;
    };
    PostgresLimitsDTO: {
      archive_ready: number;
      wal_bytes: number;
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
      Provider: string;
      URL: string;
    };
    ProviderOutcomesDTO: {
      error: number;
      ok: number;
      quota: number;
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
    RemoveTracksFromPlaylistRequest: SharedShape51;
    RemoveTracksFromPlaylistResponse: {
      removed: number;
    };
    RenamePlaylistRequest: {
      name?: string;
    };
    ReorderTracksRequest: SharedShape51;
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
    RouteLatencyStats: {
      buckets: components['schemas']['BucketCountStats'][];
      count: number;
      status: components['schemas']['StatusClassStats'];
      sum_ms: number;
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
    SourceRefDTO: SharedShape52;
    StatusClassStats: {
      '2xx': number;
      '4xx': number;
      '5xx': number;
    };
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
    TapEventDTO: {
      corr_id?: string;
      subject?: string;
      timestamp: string;
      type: string;
      user?: string;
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
    TrackAcquisitionFailed: SharedShape55;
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
    TrackAddedToPlaylist: SharedShape56;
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
    TrackRemovedFromPlaylist: SharedShape56;
    TrackRemovedFromPlaylistFrame: {
      data: components['schemas']['TrackRemovedFromPlaylist'];
      event: 'track_removed_from_playlist';
      id: string;
    };
    TrackReplaceFailed: SharedShape55;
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
    TracksAddedToPlaylist: SharedShape54;
    TracksAddedToPlaylistFrame: {
      data: components['schemas']['TracksAddedToPlaylist'];
      event: 'tracks_added_to_playlist';
      id: string;
    };
    TracksRemovedFromPlaylist: SharedShape54;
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
      code?: 'observe.principal_required';
    };
  };
};
type SharedShape3 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'auth.throttled';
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
      code?: 'auth.unavailable';
    };
  };
};
type SharedShape6 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'observe.stream_subscriber_limit' | 'auth.throttled';
    };
  };
};
type SharedShape7 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'internal' | 'observe.streaming_unsupported';
    };
  };
};
type SharedShape8 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.invalid_param';
    };
  };
};
type SharedShape9 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.too_large';
    };
  };
};
type SharedShape10 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.audio_rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape11 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.temporarily_unavailable' | 'auth.unavailable';
    };
  };
};
type SharedShape12 = {
  provider: string;
  externalId: string;
};
type SharedShape14 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.invalid_provider' | 'discovery.invalid_param';
    };
  };
};
type SharedShape15 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.content_unserved';
    };
  };
};
type SharedShape16 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape17 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.provider_error';
    };
  };
};
type SharedShape18 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?:
        'discovery.provider_rate_limited' | 'discovery.provider_circuit_open' | 'auth.unavailable';
    };
  };
};
type SharedShape19 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.provider_timeout';
    };
  };
};
type SharedShape13 = {
  '200': {
    headers: Record<string, unknown>;
    content: {
      'application/json': components['schemas']['ContentFetchResponseDTO'];
    };
  };
  '400': SharedShape14;
  '401': SharedShape1;
  '404': SharedShape15;
  '429': SharedShape16;
  '500': SharedShape4;
  '502': SharedShape17;
  '503': SharedShape18;
  '504': SharedShape19;
};
type SharedShape20 = {
  get: {
    parameters: {
      query?: {
        ids?: string;
        limit?: number;
      };
      path: SharedShape12;
    };
    responses: SharedShape13;
  };
};
type SharedShape21 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'discovery.invalid_kind' | 'discovery.invalid_param';
    };
  };
};
type SharedShape22 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'enrichment_unavailable' | 'auth.unavailable';
    };
  };
};
type SharedShape23 = {
  query: {
    kind: string;
    subtitle?: string;
    title: string;
  };
};
type SharedShape25 = {
  headers: Record<string, unknown>;
};
type SharedShape24 = {
  '204': SharedShape25;
  '400': {
    headers: Record<string, unknown>;
    content: {
      'application/problem+json': components['schemas']['Problem'] & {
        code?:
          'discovery.invalid_body' | 'discovery.invalid_event_type' | 'discovery.invalid_event';
      };
    };
  };
  '401': SharedShape1;
  '413': SharedShape9;
  '429': SharedShape16;
  '500': SharedShape4;
  '503': SharedShape5;
};
type SharedShape26 = {
  content: {
    'application/json': components['schemas']['FavoriteRequest'];
  };
};
type SharedShape27 = {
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
type SharedShape28 = {
  query?: {
    limit?: number;
    offset?: number;
    q?: string;
    sort?: string;
  };
};
type SharedShape29 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.validation_error';
    };
  };
};
type SharedShape30 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape31 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.unavailable' | 'auth.unavailable';
    };
  };
};
type SharedShape32 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
    };
  };
};
type SharedShape33 = {
  query?: {
    limit?: number;
    offset?: number;
  };
};
type SharedShape34 = {
  headers: Record<string, unknown>;
  content: {
    'application/json': components['schemas']['PlaylistResponse'];
  };
};
type SharedShape35 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.write_rate_limited' | 'auth.throttled';
    };
  };
};
type SharedShape36 = {
  path: {
    playlistId: string;
  };
};
type SharedShape37 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.invalid_id';
    };
  };
};
type SharedShape38 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.playlist_not_found';
    };
  };
};
type SharedShape39 = {
  '204': SharedShape25;
  '400': SharedShape37;
  '401': SharedShape1;
  '404': SharedShape38;
  '429': SharedShape3;
  '500': SharedShape4;
  '503': SharedShape11;
};
type SharedShape40 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.invalid_id' | 'request.invalid_body' | 'catalog.validation_error';
    };
  };
};
type SharedShape41 = {
  headers: Record<string, unknown>;
  content: {
    'application/json': components['schemas']['TrackDTO'];
  };
};
type SharedShape42 = {
  path: {
    trackId: string;
  };
};
type SharedShape43 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.track_not_found';
    };
  };
};
type SharedShape44 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'internal' | 'catalog.audio_orphaned';
    };
  };
};
type SharedShape45 = {
  headers: Record<string, unknown>;
  content: {
    'audio/*': string;
  };
};
type SharedShape46 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.track_not_found' | 'catalog.audio_not_available';
    };
  };
};
type SharedShape47 = {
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
type SharedShape48 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'catalog.invalid_track_id';
    };
  };
};
type SharedShape49 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'acquisition.cooldown_active' | 'auth.throttled';
    };
  };
};
type SharedShape50 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'acquisition.shutting_down' | 'acquisition.paused' | 'auth.unavailable';
    };
  };
};
type SharedShape51 = {
  track_ids?: components['schemas']['UUID'][];
};
type SharedShape52 = {
  external_id: string;
  provider: string;
  url: string;
};
type SharedShape53 = {
  name: string;
  playlist_id: string;
};
type SharedShape54 = {
  playlist_id: string;
  track_ids: string[];
};
type SharedShape55 = {
  reason: string;
  track_id: string;
};
type SharedShape56 = {
  playlist_id: string;
  track_id: string;
};
