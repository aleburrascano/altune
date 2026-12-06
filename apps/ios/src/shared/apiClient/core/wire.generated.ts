import type { ApiErrorCode } from '@shared/failure';
export interface paths {
  readonly '/observe/acquisition': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['AcquisitionStatusDTO'];
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/observe/eval': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['EvalStatusDTO'];
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/observe/events/stream': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'text/event-stream': components['schemas']['TapEventDTO'];
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape6;
        readonly '500': SharedShape7;
        readonly '503': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'observe.event_feed_unavailable' | 'auth.unavailable';
            };
          };
        };
      };
    };
  };
  readonly '/observe/health': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['HealthResponse'];
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/observe/logs/stream': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'text/event-stream': components['schemas']['CapturedRecord'];
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape6;
        readonly '500': SharedShape7;
        readonly '503': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'observe.stream_unavailable' | 'auth.unavailable';
            };
          };
        };
      };
    };
  };
  readonly '/observe/metrics/live': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['LiveMetricsResponse'];
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/observe/postgres': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['PostgresHealthResponse'];
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/observe/quality/discography': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly by?: 'artist' | 'provider' | 'contamination_band';
          readonly window_days?: number;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['DiscographyQualityResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'observe.invalid_group_by' | 'observe.invalid_window_days';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
        readonly '504': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'observe.discography_quality_timeout';
            };
          };
        };
      };
    };
  };
  readonly '/observe/slis/client': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly since_ms: number;
          readonly until_ms?: number;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ClientSLIResponse'];
          };
        };
        readonly '400': SharedShape8;
        readonly '401': SharedShape1;
        readonly '403': SharedShape2;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/v1/audio-urls': {
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['ResolveAudioURLsRequest'];
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ResolveAudioURLsResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'library.validation_error'
                | 'catalog.batch_too_large'
                | 'library.batch_too_large'
                | 'catalog.invalid_track_id'
                | 'library.invalid_track_id';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '413': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/discovery/albums/{provider}/{externalId}/tracks': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly artist?: string;
          readonly ids?: string;
          readonly limit?: number;
          readonly mbid?: string;
          readonly title?: string;
        };
        readonly path: SharedShape12;
      };
      readonly responses: SharedShape13;
    };
  };
  readonly '/v1/discovery/artists/{provider}/{externalId}/albums': SharedShape20;
  readonly '/v1/discovery/artists/{provider}/{externalId}/content': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly albums_limit?: number;
          readonly ids?: string;
          readonly tracks_limit?: number;
        };
        readonly path: SharedShape12;
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ArtistContentResponseDTO'];
          };
        };
        readonly '400': SharedShape14;
        readonly '401': SharedShape1;
        readonly '404': SharedShape15;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '502': SharedShape17;
        readonly '503': SharedShape18;
        readonly '504': SharedShape19;
      };
    };
  };
  readonly '/v1/discovery/artists/{provider}/{externalId}/top-tracks': SharedShape20;
  readonly '/v1/discovery/artists/{provider}/{externalId}/unreleased': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly ids?: string;
          readonly name?: string;
        };
        readonly path: SharedShape12;
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['UnreleasedResponseDTO'];
          };
        };
        readonly '400': SharedShape14;
        readonly '401': SharedShape1;
        readonly '404': SharedShape15;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '502': SharedShape17;
        readonly '503': SharedShape18;
        readonly '504': SharedShape19;
      };
    };
  };
  readonly '/v1/discovery/enrichment': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly kind: string;
          readonly mbid?: string;
          readonly subtitle?: string;
          readonly title?: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['EnrichmentResponseDTO'];
          };
        };
        readonly '400': SharedShape21;
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape22;
      };
    };
  };
  readonly '/v1/discovery/enrichment/deezer': {
    readonly get: {
      readonly parameters: SharedShape23;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['DeezerEnrichmentResponseDTO'];
          };
        };
        readonly '400': SharedShape21;
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape22;
      };
    };
  };
  readonly '/v1/discovery/events': {
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['DiscoveryEventRequest'];
        };
      };
      readonly responses: SharedShape24;
    };
  };
  readonly '/v1/discovery/favorites': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['FavoritesResponse'];
          };
        };
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
    readonly put: {
      readonly requestBody: SharedShape26;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['FavoriteDTO'];
          };
        };
        readonly '400': SharedShape27;
        readonly '401': SharedShape1;
        readonly '409': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'discovery.favorites_full' | 'search.favorites_full';
            };
          };
        };
        readonly '413': SharedShape9;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
    readonly delete: {
      readonly requestBody: SharedShape26;
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': SharedShape27;
        readonly '401': SharedShape1;
        readonly '413': SharedShape9;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/v1/discovery/lyrics': {
    readonly get: {
      readonly parameters: SharedShape23;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['LyricsResponseDTO'];
          };
        };
        readonly '400': SharedShape21;
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape22;
      };
    };
  };
  readonly '/v1/discovery/search': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly kinds?: string;
          readonly limit?: number;
          readonly offset?: number;
          readonly q: string;
          readonly save_history?: string;
          readonly search_id?: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['DiscoverySearchResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'discovery.q_required'
                | 'search.q_required'
                | 'discovery.invalid_param'
                | 'search.invalid_param'
                | 'discovery.invalid_kind'
                | 'search.invalid_kind';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'discovery.all_providers_failed'
                | 'search.all_providers_failed'
                | 'auth.unavailable';
            };
          };
        };
      };
    };
  };
  readonly '/v1/discovery/search-history': {
    readonly get: {
      readonly parameters: {
        readonly query?: SharedShape28;
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['SearchHistoryResponse'];
          };
        };
        readonly '400': SharedShape8;
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['RecordSearchHistoryRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'discovery.invalid_body'
                | 'search.invalid_body'
                | 'discovery.invalid_param'
                | 'search.invalid_param';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '413': SharedShape9;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
    readonly delete: {
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/v1/discovery/suggest': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly limit?: number;
          readonly q: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['SuggestResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'discovery.q_required'
                | 'search.q_required'
                | 'discovery.invalid_param'
                | 'search.invalid_param';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/v1/discovery/tracks/{provider}/{externalId}/related': {
    readonly get: {
      readonly parameters: {
        readonly query?: SharedShape28;
        readonly path: SharedShape12;
      };
      readonly responses: SharedShape13;
    };
  };
  readonly '/v1/discovery/unreleased/search': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly q?: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['UnreleasedSearchResponseDTO'];
          };
        };
        readonly '400': SharedShape8;
        readonly '401': SharedShape1;
        readonly '429': SharedShape16;
        readonly '500': SharedShape4;
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/v1/events': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'text/event-stream': components['schemas']['StreamFrame'];
          };
        };
        readonly '401': SharedShape1;
        readonly '429': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'eventstream.too_many_streams' | 'auth.throttled';
            };
          };
        };
        readonly '500': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'eventstream.streaming_unsupported';
            };
          };
        };
        readonly '503': SharedShape5;
      };
    };
  };
  readonly '/v1/library/albums': {
    readonly get: {
      readonly parameters: SharedShape29;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListAlbumsResponse'];
          };
        };
        readonly '400': SharedShape30;
        readonly '401': SharedShape1;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/library/artists': {
    readonly get: {
      readonly parameters: SharedShape29;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListArtistsResponse'];
          };
        };
        readonly '400': SharedShape30;
        readonly '401': SharedShape1;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/playback/queue-state': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['QueueStateResponse'];
          };
        };
        readonly '401': SharedShape1;
        readonly '429': SharedShape31;
        readonly '500': SharedShape4;
        readonly '503': SharedShape32;
      };
    };
    readonly put: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['SaveQueueRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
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
        readonly '401': SharedShape1;
        readonly '409': SharedShape33;
        readonly '413': SharedShape9;
        readonly '429': SharedShape31;
        readonly '500': SharedShape4;
        readonly '503': SharedShape32;
      };
    };
    readonly delete: {
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '401': SharedShape1;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape32;
      };
    };
  };
  readonly '/v1/playback/queue-state/position': {
    readonly put: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['SaveQueuePositionRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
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
        readonly '401': SharedShape1;
        readonly '409': SharedShape33;
        readonly '413': SharedShape9;
        readonly '429': SharedShape31;
        readonly '500': SharedShape4;
        readonly '503': SharedShape32;
      };
    };
  };
  readonly '/v1/playlists': {
    readonly get: {
      readonly parameters: SharedShape34;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListPlaylistsResponse'];
          };
        };
        readonly '400': SharedShape30;
        readonly '401': SharedShape1;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['CreatePlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape35;
        readonly '201': SharedShape35;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'library.validation_error'
                | 'catalog.too_many_playlists'
                | 'library.too_many_playlists';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '413': SharedShape9;
        readonly '429': SharedShape36;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}': {
    readonly get: {
      readonly parameters: SharedShape37;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['PlaylistDetailResponse'];
          };
        };
        readonly '400': SharedShape38;
        readonly '401': SharedShape1;
        readonly '404': SharedShape39;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
    readonly delete: {
      readonly parameters: SharedShape37;
      readonly responses: SharedShape40;
    };
    readonly patch: {
      readonly parameters: SharedShape37;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['RenamePlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape35;
        readonly '400': SharedShape41;
        readonly '401': SharedShape1;
        readonly '404': SharedShape39;
        readonly '413': SharedShape9;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}/tracks': {
    readonly post: {
      readonly parameters: SharedShape37;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['AddTrackToPlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'request.invalid_id'
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'library.validation_error'
                | 'catalog.playlist_full'
                | 'library.playlist_full';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '404': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'catalog.playlist_not_found'
                | 'library.playlist_not_found'
                | 'catalog.track_not_found'
                | 'library.track_not_found';
            };
          };
        };
        readonly '409': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                'catalog.track_already_in_playlist' | 'library.track_already_in_playlist';
            };
          };
        };
        readonly '413': SharedShape9;
        readonly '429': SharedShape36;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
    readonly delete: {
      readonly parameters: SharedShape37;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['RemoveTracksFromPlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['RemoveTracksFromPlaylistResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'request.invalid_id'
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'library.validation_error'
                | 'catalog.track_ids_required'
                | 'library.track_ids_required';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '404': SharedShape39;
        readonly '413': SharedShape9;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}/tracks/batch': {
    readonly post: {
      readonly parameters: SharedShape37;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['AddTracksToPlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['AddTracksToPlaylistResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'request.invalid_id'
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'library.validation_error'
                | 'catalog.track_ids_required'
                | 'library.track_ids_required'
                | 'catalog.playlist_full'
                | 'library.playlist_full';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '404': SharedShape39;
        readonly '413': SharedShape9;
        readonly '429': SharedShape36;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}/tracks/reorder': {
    readonly patch: {
      readonly parameters: SharedShape37;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['ReorderTracksRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': SharedShape41;
        readonly '401': SharedShape1;
        readonly '404': SharedShape39;
        readonly '413': SharedShape9;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}/tracks/{trackId}': {
    readonly delete: {
      readonly parameters: {
        readonly path: {
          readonly playlistId: string;
          readonly trackId: string;
        };
      };
      readonly responses: SharedShape40;
    };
  };
  readonly '/v1/public/auth-failures': {
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['AuthFailureRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'auth_failure.invalid_body';
            };
          };
        };
        readonly '413': SharedShape9;
        readonly '429': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'discovery.rate_limited' | 'search.rate_limited';
            };
          };
        };
        readonly '500': SharedShape4;
      };
    };
  };
  readonly '/v1/telemetry/events': {
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['ClientEventRequest'];
        };
      };
      readonly responses: SharedShape24;
    };
  };
  readonly '/v1/tracks': {
    readonly get: {
      readonly parameters: SharedShape29;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListTracksResponse'];
          };
        };
        readonly '400': SharedShape30;
        readonly '401': SharedShape1;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['CreateTrackRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape42;
        readonly '201': SharedShape42;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'request.invalid_body'
                | 'catalog.validation_error'
                | 'library.validation_error'
                | 'catalog.library_full'
                | 'library.library_full';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '413': SharedShape9;
        readonly '429': SharedShape36;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/tracks/featured-backfill': {
    readonly post: {
      readonly parameters: SharedShape34;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['BackfillFeaturedResponse'];
          };
        };
        readonly '400': SharedShape30;
        readonly '401': SharedShape1;
        readonly '409': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'catalog.backfill_in_progress' | 'library.backfill_in_progress';
            };
          };
        };
        readonly '429': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'catalog.backfill_cooling_down'
                | 'library.backfill_cooling_down'
                | 'auth.throttled';
            };
          };
        };
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/tracks/featuring': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly deezer_id?: number;
          readonly mbid?: string;
          readonly name?: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListFeaturingResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'catalog.validation_error'
                | 'library.validation_error'
                | 'catalog.featured_artist_key_required'
                | 'library.featured_artist_key_required'
                | 'catalog.invalid_deezer_id'
                | 'library.invalid_deezer_id';
            };
          };
        };
        readonly '401': SharedShape1;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/tracks/{trackId}': {
    readonly delete: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': SharedShape38;
        readonly '401': SharedShape1;
        readonly '404': SharedShape44;
        readonly '429': SharedShape3;
        readonly '500': SharedShape45;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/audio': {
    readonly get: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '200': SharedShape46;
        readonly '206': SharedShape46;
        readonly '400': SharedShape38;
        readonly '401': SharedShape1;
        readonly '404': SharedShape47;
        readonly '429': SharedShape10;
        readonly '500': SharedShape45;
        readonly '503': SharedShape48;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/audio/recover': {
    readonly post: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '202': SharedShape25;
        readonly '400': SharedShape38;
        readonly '401': SharedShape1;
        readonly '404': SharedShape47;
        readonly '429': SharedShape10;
        readonly '500': SharedShape45;
        readonly '503': SharedShape48;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/reacquire': {
    readonly post: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '202': SharedShape25;
        readonly '400': SharedShape49;
        readonly '401': SharedShape1;
        readonly '404': SharedShape44;
        readonly '409': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'acquisition.job_in_flight'
                | 'download.job_in_flight'
                | 'acquisition.reacquire_not_ready'
                | 'download.reacquire_not_ready';
            };
          };
        };
        readonly '429': SharedShape50;
        readonly '500': SharedShape4;
        readonly '503': SharedShape51;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/retry': {
    readonly post: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '202': SharedShape25;
        readonly '400': SharedShape49;
        readonly '401': SharedShape1;
        readonly '404': SharedShape44;
        readonly '409': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'acquisition.job_in_flight'
                | 'download.job_in_flight'
                | 'acquisition.retry_not_failed'
                | 'download.retry_not_failed';
            };
          };
        };
        readonly '429': SharedShape50;
        readonly '500': SharedShape4;
        readonly '503': SharedShape51;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/status': {
    readonly get: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['TrackStatusResponse'];
          };
        };
        readonly '400': SharedShape38;
        readonly '401': SharedShape1;
        readonly '404': SharedShape44;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/track-number': {
    readonly patch: {
      readonly parameters: SharedShape43;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['SetTrackNumberRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape25;
        readonly '400': SharedShape41;
        readonly '401': SharedShape1;
        readonly '404': SharedShape44;
        readonly '413': SharedShape9;
        readonly '429': SharedShape3;
        readonly '500': SharedShape4;
        readonly '503': SharedShape11;
      };
    };
  };
}
export interface components {
  readonly schemas: {
    readonly AcquisitionJobDTO: {
      readonly album?: string;
      readonly artist?: string;
      readonly elapsed_ms: number;
      readonly provenance?: string;
      readonly reason?: string;
      readonly scheduled_at: string;
      readonly source?: string;
      readonly source_url?: string;
      readonly stage?: string;
      readonly state: string;
      readonly title?: string;
      readonly track_id: string;
    };
    readonly AcquisitionStage: 'search' | 'select' | 'download' | 'tag' | 'store' | 'update_track';
    readonly AcquisitionStatusDTO: {
      readonly failed: number;
      readonly in_flight: number;
      readonly jobs: readonly components['schemas']['AcquisitionJobDTO'][];
      readonly oldest_pending_age_ms: number;
      readonly paused: boolean;
      readonly queue_capacity: number;
      readonly queue_depth: number;
      readonly queue_depth_known: boolean;
      readonly recent: readonly components['schemas']['AcquisitionJobDTO'][];
      readonly rejected: number;
      readonly succeeded: number;
      readonly verification: components['schemas']['AcquisitionToolsDTO'];
    };
    readonly AcquisitionToolsDTO: {
      readonly ffmpeg: boolean;
      readonly ffprobe: boolean;
      readonly fpcalc: boolean;
      readonly yt_dlp: boolean;
    };
    readonly AddTrackToPlaylistRequest: {
      readonly track_id?: components['schemas']['UUID'];
    };
    readonly AddTracksToPlaylistRequest: SharedShape52;
    readonly AddTracksToPlaylistResponse: {
      readonly added: number;
      readonly skipped: number;
    };
    readonly AlbumGroupDTO: {
      readonly album: string;
      readonly artist: string;
      readonly artwork_url: null | string;
      readonly key: string;
      readonly most_recent_added_at: string;
      readonly track_count: number;
      readonly year: null | number;
    };
    readonly ArtistContentResponseDTO: {
      readonly albums: components['schemas']['ContentFetchResponseDTO'];
      readonly top_tracks: components['schemas']['ContentFetchResponseDTO'];
    };
    readonly ArtistGroupDTO: {
      readonly artist: string;
      readonly artwork_url: null | string;
      readonly key: string;
      readonly most_recent_added_at: string;
      readonly track_count: number;
    };
    readonly ArtworkPath:
      | 'none'
      | 'provider'
      | 'cache'
      | 'degraded'
      | 'pending'
      | 'name'
      | 'identity'
      | 'durable-identity';
    readonly AudioLinkDTO: SharedShape53;
    readonly AudioURLDTO: {
      readonly expires_at: string;
      readonly track_id: components['schemas']['UUID'];
      readonly url: string;
      readonly version: string;
    };
    readonly AuthFailureRequest: {
      readonly app_version?: null | string;
      readonly reason?: null | string;
    };
    readonly BackfillFeaturedResponse: {
      readonly failed: number;
      readonly next_offset: number;
      readonly scanned: number;
      readonly truncated: boolean;
      readonly updated: number;
    };
    readonly BucketCountStats: {
      readonly count: number;
      readonly le_ms: string;
    };
    readonly CacheDTO: {
      readonly fetched_at: null | string;
      readonly hit: boolean;
    };
    readonly CapturedRecord: {
      readonly attrs?: Record<string, string>;
      readonly level: string;
      readonly msg: string;
      readonly time: string;
    };
    readonly CatalogSourceRequest: {
      readonly external_id?: string;
      readonly provider?: string;
    };
    readonly ClientEventPayload: Record<string, unknown>;
    readonly ClientEventRequest: {
      readonly client_occurred_at?: string;
      readonly correlation_id?: string;
      readonly event_id?: string;
      readonly payload?: null | components['schemas']['ClientEventPayload'];
      readonly query_norm?: string;
      readonly search_id?: string;
      readonly type?: components['schemas']['ClientEventType'];
    };
    readonly ClientEventType:
      | 'playback_health'
      | 'search_detail_health'
      | 'download_ui'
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
    readonly ClientSLIResponse: {
      readonly auth_failed: number;
      readonly play_attempt: number;
      readonly play_ok: number;
      readonly signin_ok: number;
      readonly since_ms: number;
      readonly until_ms: number;
    };
    readonly CollapsedArtistDTO: {
      readonly extras: components['schemas']['ExtrasDTO'];
      readonly image_url?: string;
      readonly sources: readonly components['schemas']['ProviderLink'][];
      readonly subtitle: string;
      readonly title: string;
    };
    readonly ContentFetchResponseDTO: {
      readonly code?: string;
      readonly items: readonly components['schemas']['SearchResultDTO'][];
      readonly partial: boolean;
      readonly provider_name: string;
      readonly status: string;
    };
    readonly CreatePlaylistRequest: SharedShape54;
    readonly CreateTrackRequest: {
      readonly album?: null | string;
      readonly album_artist?: null | string;
      readonly artist?: string;
      readonly artwork_url?: null | string;
      readonly duration_seconds?: null | number;
      readonly explicit?: null | boolean;
      readonly featured_artists?: readonly components['schemas']['FeaturedArtistRequest'][];
      readonly genre?: null | string;
      readonly isrc?: null | string;
      readonly mbid?: null | string;
      readonly source_url?: null | string;
      readonly sources?: readonly components['schemas']['CatalogSourceRequest'][];
      readonly title?: string;
      readonly track_number?: null | number;
      readonly year?: null | number;
    };
    readonly CurrentTrackResponse: {
      readonly acquisition_status: string;
      readonly artist: string;
      readonly artwork_url: null | string;
      readonly duration_seconds: null | number;
      readonly id: string;
      readonly title: string;
    };
    readonly DeezerEnrichmentResponseDTO: {
      readonly bpm: number;
      readonly degraded: boolean;
      readonly explicit: boolean;
      readonly featured_artists?: readonly components['schemas']['SearchFeaturedArtistDTO'][];
      readonly gain: number;
      readonly genres: readonly string[];
      readonly has_content: boolean;
      readonly label: string;
      readonly record_type: string;
      readonly upc: string;
    };
    readonly DependencyDetailDTO: {
      readonly auth_error?: string;
      readonly auth_latency_ms: number;
      readonly checked_at: string;
      readonly db_error?: string;
      readonly db_latency_ms: number;
      readonly redis_error?: string;
      readonly redis_latency_ms: number;
    };
    readonly DiscographyCaseDTO: {
      readonly artist: string;
      readonly artist_ref: string;
      readonly last_seen: string;
      readonly provider_counts: Record<string, number> | null;
      readonly releases: number;
      readonly single_provider: number;
      readonly single_provider_no_id: number;
    };
    readonly DiscographyQualityResponse: {
      readonly cases: readonly components['schemas']['DiscographyCaseDTO'][];
      readonly group_by: string;
      readonly last_sample_at: string;
      readonly suspect_rate: number;
      readonly window_days: number;
    };
    readonly DiscoveryEventRequest: {
      readonly client_occurred_at?: string;
      readonly correlation_id?: string;
      readonly event_id?: string;
      readonly payload?: null | components['schemas']['EventPayloadDTO'];
      readonly query_norm?: string;
      readonly search_id?: string;
      readonly type?: components['schemas']['EventTypeName'];
    };
    readonly DiscoverySearchResponse: {
      readonly cache: components['schemas']['CacheDTO'];
      readonly corrected_query?: string;
      readonly exploration?: boolean;
      readonly has_more: boolean;
      readonly offset: number;
      readonly original_query?: string;
      readonly partial: boolean;
      readonly providers: readonly components['schemas']['ProviderStatusDTO'][];
      readonly query: string;
      readonly query_norm: string;
      readonly related?: readonly components['schemas']['RelatedGroupDTO'][];
      readonly results: readonly components['schemas']['SearchResultDTO'][];
      readonly search_id: string;
      readonly sections: readonly components['schemas']['ResultSectionDTO'][];
      readonly top_result?: components['schemas']['SearchResultDTO'];
      readonly total: number;
    };
    readonly EnrichmentResponseDTO: {
      readonly artwork_url: string;
      readonly degraded: boolean;
      readonly external_ids: Record<string, string> | null;
      readonly genres: readonly string[];
      readonly has_content: boolean;
      readonly mbid: string;
      readonly primary_type: string;
      readonly rating: number;
      readonly rating_votes: number;
      readonly secondary_types: readonly string[];
      readonly year: number;
    };
    readonly ErrorCodeKinds: {
      readonly 'acquisition.cooldown_active': 'rate_limited';
      readonly 'acquisition.job_in_flight': 'conflict';
      readonly 'acquisition.paused': 'unavailable';
      readonly 'acquisition.reacquire_not_ready': 'conflict';
      readonly 'acquisition.retry_not_failed': 'conflict';
      readonly 'acquisition.shutting_down': 'unavailable';
      readonly 'auth.throttled': 'rate_limited';
      readonly 'auth.token_claim_invalid_aud': 'unauthenticated';
      readonly 'auth.token_claim_invalid_iat': 'unauthenticated';
      readonly 'auth.token_claim_invalid_iss': 'unauthenticated';
      readonly 'auth.token_claim_invalid_sub': 'unauthenticated';
      readonly 'auth.token_claim_missing_exp': 'unauthenticated';
      readonly 'auth.token_expired': 'unauthenticated';
      readonly 'auth.token_invalid': 'unauthenticated';
      readonly 'auth.token_malformed': 'unauthenticated';
      readonly 'auth.token_missing': 'unauthenticated';
      readonly 'auth.token_revoked': 'unauthenticated';
      readonly 'auth.token_signature_invalid': 'unauthenticated';
      readonly 'auth.unavailable': 'unavailable';
      readonly 'auth_failure.invalid_body': 'invalid';
      readonly 'catalog.audio_not_available': 'not_found';
      readonly 'catalog.audio_orphaned': 'internal';
      readonly 'catalog.audio_rate_limited': 'rate_limited';
      readonly 'catalog.audio_temporarily_unavailable': 'unavailable';
      readonly 'catalog.backfill_cooling_down': 'rate_limited';
      readonly 'catalog.backfill_in_progress': 'conflict';
      readonly 'catalog.batch_too_large': 'invalid';
      readonly 'catalog.featured_artist_key_required': 'invalid';
      readonly 'catalog.invalid_deezer_id': 'invalid';
      readonly 'catalog.invalid_track_id': 'invalid';
      readonly 'catalog.library_full': 'invalid';
      readonly 'catalog.playlist_full': 'invalid';
      readonly 'catalog.playlist_not_found': 'not_found';
      readonly 'catalog.temporarily_unavailable': 'unavailable';
      readonly 'catalog.too_many_playlists': 'invalid';
      readonly 'catalog.track_already_in_playlist': 'conflict';
      readonly 'catalog.track_ids_required': 'invalid';
      readonly 'catalog.track_not_found': 'not_found';
      readonly 'catalog.validation_error': 'invalid';
      readonly 'catalog.write_rate_limited': 'rate_limited';
      readonly 'discovery.all_providers_failed': 'unavailable';
      readonly 'discovery.content_unserved': 'not_found';
      readonly 'discovery.favorites_full': 'conflict';
      readonly 'discovery.invalid_body': 'invalid';
      readonly 'discovery.invalid_event': 'invalid';
      readonly 'discovery.invalid_event_type': 'invalid';
      readonly 'discovery.invalid_favorite': 'invalid';
      readonly 'discovery.invalid_kind': 'invalid';
      readonly 'discovery.invalid_param': 'invalid';
      readonly 'discovery.invalid_provider': 'invalid';
      readonly 'discovery.provider_circuit_open': 'unavailable';
      readonly 'discovery.provider_error': 'upstream_failed';
      readonly 'discovery.provider_rate_limited': 'unavailable';
      readonly 'discovery.provider_timeout': 'timeout';
      readonly 'discovery.q_required': 'invalid';
      readonly 'discovery.rate_limited': 'rate_limited';
      readonly 'download.cooldown_active': 'rate_limited';
      readonly 'download.job_in_flight': 'conflict';
      readonly 'download.paused': 'unavailable';
      readonly 'download.reacquire_not_ready': 'conflict';
      readonly 'download.retry_not_failed': 'conflict';
      readonly 'download.shutting_down': 'unavailable';
      readonly enrichment_unavailable: 'unavailable';
      readonly 'eventstream.streaming_unsupported': 'internal';
      readonly 'eventstream.too_many_streams': 'rate_limited';
      readonly internal: 'internal';
      readonly 'library.audio_not_available': 'not_found';
      readonly 'library.audio_orphaned': 'internal';
      readonly 'library.audio_rate_limited': 'rate_limited';
      readonly 'library.audio_temporarily_unavailable': 'unavailable';
      readonly 'library.backfill_cooling_down': 'rate_limited';
      readonly 'library.backfill_in_progress': 'conflict';
      readonly 'library.batch_too_large': 'invalid';
      readonly 'library.featured_artist_key_required': 'invalid';
      readonly 'library.invalid_deezer_id': 'invalid';
      readonly 'library.invalid_track_id': 'invalid';
      readonly 'library.library_full': 'invalid';
      readonly 'library.playlist_full': 'invalid';
      readonly 'library.playlist_not_found': 'not_found';
      readonly 'library.temporarily_unavailable': 'unavailable';
      readonly 'library.too_many_playlists': 'invalid';
      readonly 'library.track_already_in_playlist': 'conflict';
      readonly 'library.track_ids_required': 'invalid';
      readonly 'library.track_not_found': 'not_found';
      readonly 'library.validation_error': 'invalid';
      readonly 'library.write_rate_limited': 'rate_limited';
      readonly 'observe.discography_quality_timeout': 'timeout';
      readonly 'observe.event_feed_unavailable': 'unavailable';
      readonly 'observe.invalid_group_by': 'invalid';
      readonly 'observe.invalid_window_days': 'invalid';
      readonly 'observe.principal_required': 'forbidden';
      readonly 'observe.stream_subscriber_limit': 'rate_limited';
      readonly 'observe.stream_unavailable': 'unavailable';
      readonly 'observe.streaming_unsupported': 'internal';
      readonly 'playback.current_idx_out_of_range': 'invalid';
      readonly 'playback.current_track_id_missing': 'invalid';
      readonly 'playback.malformed_track_id': 'invalid';
      readonly 'playback.natural_order_mismatch': 'invalid';
      readonly 'playback.position_ms_negative': 'invalid';
      readonly 'playback.queue_position_mismatch': 'conflict';
      readonly 'playback.queue_too_long': 'invalid';
      readonly 'playback.rate_limited': 'rate_limited';
      readonly 'playback.stale_queue_write': 'conflict';
      readonly 'playback.string_contains_nul': 'invalid';
      readonly 'playback.string_too_long': 'invalid';
      readonly 'playback.unavailable': 'unavailable';
      readonly 'playback.unknown_repeat_mode': 'invalid';
      readonly 'playback.unknown_source_kind': 'invalid';
      readonly 'playback.unrecognized_source_id': 'invalid';
      readonly 'request.invalid_body': 'invalid';
      readonly 'request.invalid_id': 'invalid';
      readonly 'request.timeout': 'timeout';
      readonly 'request.too_large': 'too_large';
      readonly 'search.all_providers_failed': 'unavailable';
      readonly 'search.content_unserved': 'not_found';
      readonly 'search.favorites_full': 'conflict';
      readonly 'search.invalid_body': 'invalid';
      readonly 'search.invalid_event': 'invalid';
      readonly 'search.invalid_event_type': 'invalid';
      readonly 'search.invalid_favorite': 'invalid';
      readonly 'search.invalid_kind': 'invalid';
      readonly 'search.invalid_param': 'invalid';
      readonly 'search.invalid_provider': 'invalid';
      readonly 'search.provider_circuit_open': 'unavailable';
      readonly 'search.provider_error': 'upstream_failed';
      readonly 'search.provider_rate_limited': 'unavailable';
      readonly 'search.provider_timeout': 'timeout';
      readonly 'search.q_required': 'invalid';
      readonly 'search.rate_limited': 'rate_limited';
    };
    readonly EvalQueryDTO: {
      readonly expect: string;
      readonly passed: boolean;
      readonly position: number;
      readonly query: string;
    };
    readonly EvalStatusDTO: {
      readonly baseline?: null | number;
      readonly enabled: boolean;
      readonly error?: string;
      readonly errored?: number;
      readonly last_run?: null | string;
      readonly paused: boolean;
      readonly queries?: readonly components['schemas']['EvalQueryDTO'][];
      readonly score?: null | number;
      readonly state: string;
    };
    readonly EventPayloadDTO: {
      readonly dwell_ms?: number;
      readonly result_signature?: string;
      readonly session_id?: string;
      readonly tail_noise_top5?: number;
      readonly zero_result?: boolean;
    } & Record<string, unknown>;
    readonly EventTypeName:
      | 'client_error'
      | 'completed'
      | 'download_failed'
      | 'download_ui'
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
      | 'search_detail_health'
      | 'search_failed'
      | 'skip'
      | 'sse_reconnect'
      | 'user_action'
      | 'wrong_album'
      | 'acquisition_ui'
      | 'detail_health';
    readonly ExtrasDTO: {
      readonly album?: string;
      readonly apple_digital_master?: boolean;
      readonly area?: string;
      readonly artist_type?: string;
      readonly artwork_path?: components['schemas']['ArtworkPath'];
      readonly bio?: string;
      readonly collapsed_artists?: readonly components['schemas']['CollapsedArtistDTO'][];
      readonly composer?: string;
      readonly copyright?: string;
      readonly disambiguation?: string;
      readonly disc_number?: number;
      readonly duration?: number;
      readonly explicit?: null | boolean;
      readonly featured_artists?: readonly components['schemas']['SearchFeaturedArtistDTO'][];
      readonly genre?: string;
      readonly genre_id?: number;
      readonly has_lyrics?: boolean;
      readonly isrc?: string;
      readonly likes_count?: number;
      readonly mb_tags?: string;
      readonly mbid?: string;
      readonly nb_fan?: number;
      readonly owned_acquisition_status?: string;
      readonly owned_track_id?: string;
      readonly playback_count?: number;
      readonly preview_url?: string;
      readonly rank?: number;
      readonly record_label?: string;
      readonly record_type?: components['schemas']['RecordType'];
      readonly release_date?: string;
      readonly reposts_count?: number;
      readonly resolution_tier?: string;
      readonly secondary_types?: string;
      readonly source?: string;
      readonly top_pick?: boolean;
      readonly track_count?: number;
      readonly track_number?: number;
      readonly upc?: string;
      readonly year?: number;
    };
    readonly FavoriteDTO: {
      readonly image_url?: string;
      readonly key: string;
      readonly kind: string;
      readonly subtitle?: string;
      readonly title: string;
    };
    readonly FavoriteRequest: {
      readonly image_url?: string;
      readonly kind?: string;
      readonly subtitle?: string;
      readonly title?: string;
    };
    readonly FavoritesResponse: {
      readonly items: readonly components['schemas']['FavoriteDTO'][];
      readonly total: number;
    };
    readonly FeaturedArtistDTO: {
      readonly deezer_id?: null | number;
      readonly mbid?: null | string;
      readonly name: string;
    };
    readonly FeaturedArtistRequest: {
      readonly deezer_id?: null | number;
      readonly mbid?: null | string;
      readonly name?: string;
    };
    readonly HealthResponse: {
      readonly auth: string;
      readonly db: string;
      readonly detail: components['schemas']['DependencyDetailDTO'];
      readonly goroutines: number;
      readonly heap_mb: number;
      readonly redis: string;
    };
    readonly LatencyStats: {
      readonly routes: Record<string, components['schemas']['RouteLatencyStats']> | null;
    };
    readonly ListAlbumsResponse: {
      readonly items: readonly components['schemas']['AlbumGroupDTO'][];
      readonly total: number;
    };
    readonly ListArtistsResponse: {
      readonly items: readonly components['schemas']['ArtistGroupDTO'][];
      readonly total: number;
    };
    readonly ListFeaturingResponse: {
      readonly items: readonly components['schemas']['TrackDTO'][];
      readonly total: number;
    };
    readonly ListPlaylistsResponse: {
      readonly items: readonly components['schemas']['PlaylistResponse'][];
      readonly total: number;
    };
    readonly ListTracksResponse: {
      readonly has_more: boolean;
      readonly items: readonly components['schemas']['TrackDTO'][];
      readonly limit: number;
      readonly offset: number;
      readonly total: number;
    };
    readonly LiveMetricsResponse: {
      readonly latency: components['schemas']['LatencyStats'];
      readonly providers: Record<string, components['schemas']['ProviderOutcomesDTO']> | null;
    };
    readonly LyricsResponseDTO: {
      readonly copyright: string;
      readonly degraded: boolean;
      readonly plain: string;
      readonly synced_lines: readonly components['schemas']['SyncedLineDTO'][];
      readonly writers: readonly string[];
    };
    readonly PlaylistCreated: SharedShape55;
    readonly PlaylistCreatedFrame: {
      readonly data: components['schemas']['PlaylistCreated'];
      readonly event: 'playlist_created';
      readonly id: string;
    };
    readonly PlaylistDeleted: {
      readonly playlist_id: string;
    };
    readonly PlaylistDeletedFrame: {
      readonly data: components['schemas']['PlaylistDeleted'];
      readonly event: 'playlist_deleted';
      readonly id: string;
    };
    readonly PlaylistDetailResponse: {
      readonly created_at: string;
      readonly id: components['schemas']['UUID'];
      readonly name: string;
      readonly preview_artwork_urls: readonly string[];
      readonly total_duration_seconds: number;
      readonly track_count: number;
      readonly tracks: readonly components['schemas']['TrackDTO'][];
      readonly updated_at: string;
    };
    readonly PlaylistRenamed: SharedShape55;
    readonly PlaylistRenamedFrame: {
      readonly data: components['schemas']['PlaylistRenamed'];
      readonly event: 'playlist_renamed';
      readonly id: string;
    };
    readonly PlaylistReordered: SharedShape56;
    readonly PlaylistReorderedFrame: {
      readonly data: components['schemas']['PlaylistReordered'];
      readonly event: 'playlist_reordered';
      readonly id: string;
    };
    readonly PlaylistResponse: {
      readonly created_at: string;
      readonly id: components['schemas']['UUID'];
      readonly name: string;
      readonly preview_artwork_urls: readonly string[];
      readonly track_count: number;
      readonly updated_at: string;
    };
    readonly PostgresHealthResponse: {
      readonly archive_ready: number;
      readonly archiver_failing: boolean;
      readonly breaches: readonly string[];
      readonly checked_at_ms: number;
      readonly enabled: boolean;
      readonly limits: components['schemas']['PostgresLimitsDTO'];
      readonly wal_bytes: number;
    };
    readonly PostgresLimitsDTO: {
      readonly archive_ready: number;
      readonly wal_bytes: number;
    };
    readonly Problem: {
      readonly code: ApiErrorCode;
      readonly detail: string;
      readonly instance?: string;
      readonly status: number;
      readonly title: string;
      readonly type: string;
    };
    readonly ProviderLink: {
      readonly ExternalID: string;
      readonly Provider: string;
      readonly URL: string;
    };
    readonly ProviderOutcomesDTO: {
      readonly error: number;
      readonly ok: number;
      readonly quota: number;
    };
    readonly ProviderStatusDTO: {
      readonly latency_ms: number;
      readonly provider: string;
      readonly result_count: number;
      readonly status: string;
    };
    readonly QueueSourceDTO:
      | components['schemas']['QueueSourceLibraryDTO']
      | components['schemas']['QueueSourcePlaylistDTO']
      | components['schemas']['QueueSourceSearchDTO'];
    readonly QueueSourceKind: 'library' | 'playlist' | 'search';
    readonly QueueSourceLibraryDTO: {
      readonly kind: 'library';
    };
    readonly QueueSourcePlaylistDTO: {
      readonly kind: 'playlist';
      readonly name?: string;
      readonly playlist_id: string;
    };
    readonly QueueSourceRequest: {
      readonly kind: components['schemas']['QueueSourceKind'];
      readonly name?: string;
      readonly playlist_id?: string;
      readonly query?: string;
    };
    readonly QueueSourceSearchDTO: {
      readonly kind: 'search';
      readonly query?: string;
    };
    readonly QueueStateResponse: {
      readonly current_index: number;
      readonly current_track?: components['schemas']['CurrentTrackResponse'];
      readonly current_track_unavailable?: boolean;
      readonly natural_order: readonly string[];
      readonly position_ms: number;
      readonly repeat_mode: string;
      readonly shuffled: boolean;
      readonly source: null | components['schemas']['QueueSourceDTO'];
      readonly source_id: string;
      readonly track_ids: readonly string[];
    };
    readonly RecordSearchHistoryRequest: {
      readonly query?: string;
    };
    readonly RecordType: '' | 'album' | 'single' | 'ep' | 'compilation';
    readonly RelatedGroupDTO: {
      readonly items: readonly components['schemas']['SearchResultDTO'][];
      readonly related_to: string;
      readonly relationship: string;
    };
    readonly RemoveTracksFromPlaylistRequest: SharedShape52;
    readonly RemoveTracksFromPlaylistResponse: {
      readonly removed: number;
    };
    readonly RenamePlaylistRequest: SharedShape54;
    readonly ReorderTracksRequest: SharedShape52;
    readonly ResolveAudioURLsRequest: {
      readonly track_ids?: readonly string[];
    };
    readonly ResolveAudioURLsResponse: {
      readonly prefetch_enabled: boolean;
      readonly urls: readonly components['schemas']['AudioURLDTO'][];
    };
    readonly ResultSectionDTO: {
      readonly has_more: boolean;
      readonly items: readonly components['schemas']['SearchResultDTO'][];
      readonly kind: string;
    };
    readonly ResyncData: Record<string, never>;
    readonly ResyncFrame: {
      readonly data: components['schemas']['ResyncData'];
      readonly event: 'resync';
    };
    readonly RouteLatencyStats: {
      readonly buckets: readonly components['schemas']['BucketCountStats'][];
      readonly count: number;
      readonly status: components['schemas']['StatusClassStats'];
      readonly sum_ms: number;
    };
    readonly SaveQueuePositionRequest: {
      readonly current_index?: number;
      readonly current_track_id?: string;
      readonly position_ms?: number;
    };
    readonly SaveQueueRequest: {
      readonly current_index?: number;
      readonly natural_order?: readonly string[];
      readonly position_ms?: number;
      readonly repeat_mode?: string;
      readonly shuffled?: boolean;
      readonly source?: null | components['schemas']['QueueSourceRequest'];
      readonly source_id?: string;
      readonly track_ids?: readonly string[];
    };
    readonly SearchFeaturedArtistDTO: {
      readonly deezer_id?: number;
      readonly mbid?: string;
      readonly name: string;
      readonly role: string;
    };
    readonly SearchHistoryItemDTO: {
      readonly executed_at: string;
      readonly query: string;
      readonly query_norm: string;
    };
    readonly SearchHistoryResponse: {
      readonly items: readonly components['schemas']['SearchHistoryItemDTO'][];
      readonly total: number;
    };
    readonly SearchResultDTO: {
      readonly artwork_source?: string;
      readonly confidence: string;
      readonly extras: components['schemas']['ExtrasDTO'];
      readonly favorite_key: string;
      readonly identity_key?: string;
      readonly image_url?: string;
      readonly kind: string;
      readonly result_signature: string;
      readonly sources: readonly components['schemas']['SourceRefDTO'][];
      readonly subtitle?: string;
      readonly title: string;
    };
    readonly SetTrackNumberRequest: {
      readonly track_number?: number;
    };
    readonly SourceRefDTO: SharedShape53;
    readonly StatusClassStats: {
      readonly '2xx': number;
      readonly '4xx': number;
      readonly '5xx': number;
    };
    readonly StreamFrame:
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
    readonly SuggestResponse: {
      readonly suggestions: readonly components['schemas']['SuggestionDTO'][];
    };
    readonly SuggestionDTO: {
      readonly kind: string;
      readonly popularity: number;
      readonly text: string;
    };
    readonly SyncedLineDTO: {
      readonly duration: number;
      readonly line: string;
      readonly milliseconds: number;
      readonly timecode: string;
    };
    readonly TapEventDTO: {
      readonly corr_id?: string;
      readonly subject?: string;
      readonly timestamp: string;
      readonly type: string;
      readonly user?: string;
    };
    readonly TrackAcquisitionCompleted: {
      readonly audio_ref: string;
      readonly track_id: string;
    };
    readonly TrackAcquisitionCompletedFrame: {
      readonly data: components['schemas']['TrackAcquisitionCompleted'];
      readonly event: 'track_acquisition_completed';
      readonly id: string;
    };
    readonly TrackAcquisitionFailed: SharedShape57;
    readonly TrackAcquisitionFailedFrame: {
      readonly data: components['schemas']['TrackAcquisitionFailed'];
      readonly event: 'track_acquisition_failed';
      readonly id: string;
    };
    readonly TrackAcquisitionProgress: {
      readonly artist: string;
      readonly stage: components['schemas']['AcquisitionStage'];
      readonly title: string;
      readonly track_id: string;
    };
    readonly TrackAcquisitionProgressFrame: {
      readonly data: components['schemas']['TrackAcquisitionProgress'];
      readonly event: 'track_acquisition_progress';
      readonly id: string;
    };
    readonly TrackAcquisitionStarted: {
      readonly artist: string;
      readonly title: string;
      readonly track_id: string;
    };
    readonly TrackAcquisitionStartedFrame: {
      readonly data: components['schemas']['TrackAcquisitionStarted'];
      readonly event: 'track_acquisition_started';
      readonly id: string;
    };
    readonly TrackAddedToLibraryData: components['schemas']['TrackDTO'] & SharedShape58;
    readonly TrackAddedToLibraryFrame: {
      readonly data: components['schemas']['TrackAddedToLibraryData'];
      readonly event: 'track_added_to_library';
      readonly id: string;
    };
    readonly TrackAddedToPlaylist: SharedShape59;
    readonly TrackAddedToPlaylistFrame: {
      readonly data: components['schemas']['TrackAddedToPlaylist'];
      readonly event: 'track_added_to_playlist';
      readonly id: string;
    };
    readonly TrackDTO: {
      readonly acquisition_status: string;
      readonly added_at: string;
      readonly album: null | string;
      readonly album_artist?: null | string;
      readonly artist: string;
      readonly artwork_url: null | string;
      readonly duration_seconds: null | number;
      readonly failure_message?: null | string;
      readonly failure_reason?: null | string;
      readonly featured_artists?: readonly components['schemas']['FeaturedArtistDTO'][];
      readonly genre?: null | string;
      readonly id: components['schemas']['UUID'];
      readonly identity_key: string;
      readonly isrc?: null | string;
      readonly title: string;
      readonly track_number?: null | number;
      readonly year?: null | number;
    };
    readonly TrackDeleted: SharedShape58;
    readonly TrackDeletedFrame: {
      readonly data: components['schemas']['TrackDeleted'];
      readonly event: 'track_deleted';
      readonly id: string;
    };
    readonly TrackRemovedFromPlaylist: SharedShape59;
    readonly TrackRemovedFromPlaylistFrame: {
      readonly data: components['schemas']['TrackRemovedFromPlaylist'];
      readonly event: 'track_removed_from_playlist';
      readonly id: string;
    };
    readonly TrackReplaceFailed: SharedShape57;
    readonly TrackReplaceFailedFrame: {
      readonly data: components['schemas']['TrackReplaceFailed'];
      readonly event: 'track_replace_failed';
      readonly id: string;
    };
    readonly TrackStatusResponse: {
      readonly acquisition_status: string;
      readonly failure_reason?: null | string;
      readonly id: components['schemas']['UUID'];
    };
    readonly TracksAddedToPlaylist: SharedShape56;
    readonly TracksAddedToPlaylistFrame: {
      readonly data: components['schemas']['TracksAddedToPlaylist'];
      readonly event: 'tracks_added_to_playlist';
      readonly id: string;
    };
    readonly TracksRemovedFromPlaylist: SharedShape56;
    readonly TracksRemovedFromPlaylistFrame: {
      readonly data: components['schemas']['TracksRemovedFromPlaylist'];
      readonly event: 'tracks_removed_from_playlist';
      readonly id: string;
    };
    readonly UUID: string;
    readonly UnreleasedArtistDTO: {
      readonly external_id: string;
      readonly name: string;
      readonly provider: string;
    };
    readonly UnreleasedItemDTO: {
      readonly audio_links: readonly components['schemas']['AudioLinkDTO'][];
      readonly best_version_title: string;
      readonly cover_url: null | string;
      readonly extras: components['schemas']['ExtrasDTO'];
      readonly genius_id: null | number;
      readonly genius_url: null | string;
      readonly has_media: null | boolean;
      readonly identity_key: string;
      readonly off_streaming: boolean;
      readonly open_host?: null | string;
      readonly open_url?: null | string;
      readonly quality: null | string;
      readonly quality_rank: number;
      readonly release_date: null | string;
      readonly title: string;
      readonly tracker_key: null | string;
      readonly versions?: readonly components['schemas']['UnreleasedVersionDTO'][];
    };
    readonly UnreleasedResponseDTO: {
      readonly items: readonly components['schemas']['UnreleasedItemDTO'][];
      readonly pending: boolean;
    };
    readonly UnreleasedSearchItemDTO: components['schemas']['UnreleasedItemDTO'] & {
      readonly artist: components['schemas']['UnreleasedArtistDTO'];
    };
    readonly UnreleasedSearchResponseDTO: {
      readonly items: readonly components['schemas']['UnreleasedSearchItemDTO'][];
    };
    readonly UnreleasedVersionDTO: {
      readonly audio_links?: readonly components['schemas']['AudioLinkDTO'][];
      readonly extras: components['schemas']['ExtrasDTO'];
      readonly label?: string;
      readonly open_host?: string;
      readonly open_url?: string;
      readonly quality?: string;
      readonly title: string;
    };
  };
  readonly responses: never;
  readonly parameters: never;
  readonly requestBodies: never;
  readonly headers: never;
  readonly pathItems: never;
}
interface SharedShape1 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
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
}
interface SharedShape2 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'observe.principal_required';
    };
  };
}
interface SharedShape3 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'auth.throttled';
    };
  };
}
interface SharedShape4 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'internal';
    };
  };
}
interface SharedShape5 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'auth.unavailable';
    };
  };
}
interface SharedShape6 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'observe.stream_subscriber_limit' | 'auth.throttled';
    };
  };
}
interface SharedShape7 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'internal' | 'observe.streaming_unsupported';
    };
  };
}
interface SharedShape8 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.invalid_param' | 'search.invalid_param';
    };
  };
}
interface SharedShape9 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'request.too_large';
    };
  };
}
interface SharedShape10 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        'catalog.audio_rate_limited' | 'library.audio_rate_limited' | 'auth.throttled';
    };
  };
}
interface SharedShape11 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        'catalog.temporarily_unavailable' | 'library.temporarily_unavailable' | 'auth.unavailable';
    };
  };
}
interface SharedShape12 {
  readonly provider: string;
  readonly externalId: string;
}
interface SharedShape14 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'discovery.invalid_provider'
        | 'search.invalid_provider'
        | 'discovery.invalid_param'
        | 'search.invalid_param';
    };
  };
}
interface SharedShape15 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.content_unserved' | 'search.content_unserved';
    };
  };
}
interface SharedShape16 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.rate_limited' | 'search.rate_limited' | 'auth.throttled';
    };
  };
}
interface SharedShape17 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.provider_error' | 'search.provider_error';
    };
  };
}
interface SharedShape18 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'discovery.provider_rate_limited'
        | 'search.provider_rate_limited'
        | 'discovery.provider_circuit_open'
        | 'search.provider_circuit_open'
        | 'auth.unavailable';
    };
  };
}
interface SharedShape19 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.provider_timeout' | 'search.provider_timeout';
    };
  };
}
interface SharedShape13 {
  readonly '200': {
    readonly headers: Record<string, unknown>;
    readonly content: {
      readonly 'application/json': components['schemas']['ContentFetchResponseDTO'];
    };
  };
  readonly '400': SharedShape14;
  readonly '401': SharedShape1;
  readonly '404': SharedShape15;
  readonly '429': SharedShape16;
  readonly '500': SharedShape4;
  readonly '502': SharedShape17;
  readonly '503': SharedShape18;
  readonly '504': SharedShape19;
}
interface SharedShape20 {
  readonly get: {
    readonly parameters: {
      readonly query?: {
        readonly ids?: string;
        readonly limit?: number;
      };
      readonly path: SharedShape12;
    };
    readonly responses: SharedShape13;
  };
}
interface SharedShape21 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'discovery.invalid_kind'
        | 'search.invalid_kind'
        | 'discovery.invalid_param'
        | 'search.invalid_param';
    };
  };
}
interface SharedShape22 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'enrichment_unavailable' | 'auth.unavailable';
    };
  };
}
interface SharedShape23 {
  readonly query: {
    readonly kind: string;
    readonly subtitle?: string;
    readonly title: string;
  };
}
interface SharedShape25 {
  readonly headers: Record<string, unknown>;
}
interface SharedShape24 {
  readonly '204': SharedShape25;
  readonly '400': {
    readonly headers: Record<string, unknown>;
    readonly content: {
      readonly 'application/problem+json': components['schemas']['Problem'] & {
        readonly code?:
          | 'discovery.invalid_body'
          | 'search.invalid_body'
          | 'discovery.invalid_event_type'
          | 'search.invalid_event_type'
          | 'discovery.invalid_event'
          | 'search.invalid_event';
      };
    };
  };
  readonly '401': SharedShape1;
  readonly '413': SharedShape9;
  readonly '429': SharedShape16;
  readonly '500': SharedShape4;
  readonly '503': SharedShape5;
}
interface SharedShape26 {
  readonly content: {
    readonly 'application/json': components['schemas']['FavoriteRequest'];
  };
}
interface SharedShape27 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'discovery.invalid_body'
        | 'search.invalid_body'
        | 'discovery.invalid_kind'
        | 'search.invalid_kind'
        | 'discovery.invalid_param'
        | 'search.invalid_param'
        | 'discovery.invalid_favorite'
        | 'search.invalid_favorite';
    };
  };
}
interface SharedShape28 {
  readonly limit?: number;
}
interface SharedShape29 {
  readonly query?: {
    readonly limit?: number;
    readonly offset?: number;
    readonly q?: string;
    readonly sort?: string;
  };
}
interface SharedShape30 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'catalog.validation_error' | 'library.validation_error';
    };
  };
}
interface SharedShape31 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'playback.rate_limited' | 'auth.throttled';
    };
  };
}
interface SharedShape32 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'playback.unavailable' | 'auth.unavailable';
    };
  };
}
interface SharedShape33 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
    };
  };
}
interface SharedShape34 {
  readonly query?: {
    readonly limit?: number;
    readonly offset?: number;
  };
}
interface SharedShape35 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/json': components['schemas']['PlaylistResponse'];
  };
}
interface SharedShape36 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        'catalog.write_rate_limited' | 'library.write_rate_limited' | 'auth.throttled';
    };
  };
}
interface SharedShape37 {
  readonly path: {
    readonly playlistId: string;
  };
}
interface SharedShape38 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'request.invalid_id';
    };
  };
}
interface SharedShape39 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'catalog.playlist_not_found' | 'library.playlist_not_found';
    };
  };
}
interface SharedShape40 {
  readonly '204': SharedShape25;
  readonly '400': SharedShape38;
  readonly '401': SharedShape1;
  readonly '404': SharedShape39;
  readonly '429': SharedShape3;
  readonly '500': SharedShape4;
  readonly '503': SharedShape11;
}
interface SharedShape41 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'request.invalid_id'
        | 'request.invalid_body'
        | 'catalog.validation_error'
        | 'library.validation_error';
    };
  };
}
interface SharedShape42 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/json': components['schemas']['TrackDTO'];
  };
}
interface SharedShape43 {
  readonly path: {
    readonly trackId: string;
  };
}
interface SharedShape44 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'catalog.track_not_found' | 'library.track_not_found';
    };
  };
}
interface SharedShape45 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'internal' | 'catalog.audio_orphaned' | 'library.audio_orphaned';
    };
  };
}
interface SharedShape46 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'audio/*': string;
  };
}
interface SharedShape47 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'catalog.track_not_found'
        | 'library.track_not_found'
        | 'catalog.audio_not_available'
        | 'library.audio_not_available';
    };
  };
}
interface SharedShape48 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'catalog.temporarily_unavailable'
        | 'library.temporarily_unavailable'
        | 'catalog.audio_temporarily_unavailable'
        | 'library.audio_temporarily_unavailable'
        | 'auth.unavailable';
    };
  };
}
interface SharedShape49 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'catalog.invalid_track_id' | 'library.invalid_track_id';
    };
  };
}
interface SharedShape50 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'acquisition.cooldown_active' | 'download.cooldown_active' | 'auth.throttled';
    };
  };
}
interface SharedShape51 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'acquisition.shutting_down'
        | 'download.shutting_down'
        | 'acquisition.paused'
        | 'download.paused'
        | 'auth.unavailable';
    };
  };
}
interface SharedShape52 {
  readonly track_ids?: readonly components['schemas']['UUID'][];
}
interface SharedShape53 {
  readonly external_id: string;
  readonly provider: string;
  readonly url: string;
}
interface SharedShape54 {
  readonly name?: string;
}
interface SharedShape55 {
  readonly name: string;
  readonly playlist_id: string;
}
interface SharedShape56 {
  readonly playlist_id: string;
  readonly track_ids: readonly string[];
}
interface SharedShape57 {
  readonly reason: string;
  readonly track_id: string;
}
interface SharedShape58 {
  readonly track_id: string;
}
interface SharedShape59 {
  readonly playlist_id: string;
  readonly track_id: string;
}
