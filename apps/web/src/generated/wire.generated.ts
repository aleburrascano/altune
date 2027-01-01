import type { ApiErrorCode } from '@shared/failure';
export interface paths {
  readonly '/auth/v1/.well-known/jwks.json': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['JwksBody'];
          };
        };
        readonly '500': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
  };
  readonly '/auth/v1/authorize': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly code_challenge: string;
          readonly code_challenge_method: 'S256';
          readonly provider: 'email' | 'google';
          readonly redirect_to?: string;
        };
      };
      readonly responses: SharedShape2;
    };
  };
  readonly '/auth/v1/callback': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly code?: string;
          readonly error?: string;
          readonly error_description?: string;
          readonly state?: string;
        };
      };
      readonly responses: SharedShape2;
    };
  };
  readonly '/auth/v1/logout': {
    readonly post: {
      readonly parameters: {
        readonly query?: {
          readonly scope?: 'global' | 'local' | 'others';
        };
      };
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '400': SharedShape1;
        readonly '401': SharedShape1;
        readonly '403': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
  };
  readonly '/auth/v1/recover': {
    readonly post: {
      readonly parameters: SharedShape4;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['RecoverRequest'];
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['EmptyBody'];
          };
        };
        readonly '400': SharedShape1;
        readonly '429': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
  };
  readonly '/auth/v1/signup': {
    readonly post: {
      readonly parameters: SharedShape4;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['SignUpRequest'];
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['SignUpResponse'];
          };
        };
        readonly '400': SharedShape1;
        readonly '422': SharedShape1;
        readonly '429': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
  };
  readonly '/auth/v1/token': {
    readonly post: {
      readonly parameters: {
        readonly query: {
          readonly grant_type: 'password' | 'refresh_token' | 'pkce';
        };
      };
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['TokenRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape5;
        readonly '400': SharedShape1;
        readonly '429': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
  };
  readonly '/auth/v1/user': {
    readonly get: {
      readonly responses: {
        readonly '200': SharedShape6;
        readonly '401': SharedShape1;
        readonly '403': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
    readonly put: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['UpdateUserRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape6;
        readonly '400': SharedShape1;
        readonly '401': SharedShape1;
        readonly '403': SharedShape1;
        readonly '422': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
  };
  readonly '/auth/v1/verify': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly redirect_to?: string;
          readonly token: string;
          readonly type: SharedShape7;
        };
      };
      readonly responses: {
        readonly '303': SharedShape3;
        readonly '400': SharedShape1;
        readonly '429': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['VerifyRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape5;
        readonly '400': SharedShape1;
        readonly '403': SharedShape1;
        readonly '429': SharedShape1;
        readonly '503': SharedShape1;
      };
    };
  };
  readonly '/observe/acquisition': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['AcquisitionStatusDTO'];
          };
        };
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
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
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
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
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape13;
        readonly '500': SharedShape14;
        readonly '503': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'observe.event_feed_unavailable'
                | 'auth.unavailable'
                | 'service.unavailable';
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
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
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
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape13;
        readonly '500': SharedShape14;
        readonly '503': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?:
                | 'observe.stream_unavailable'
                | 'auth.unavailable'
                | 'service.unavailable';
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
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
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
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
  };
  readonly '/observe/slos': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['SlosResponse'];
          };
        };
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
  };
  readonly '/observe/telemetry/coverage': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly window_hours?: number;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['CoverageResponse'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'observe.invalid_window_days';
            };
          };
        };
        readonly '401': SharedShape8;
        readonly '403': SharedShape9;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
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
        readonly '401': SharedShape8;
        readonly '413': SharedShape15;
        readonly '429': SharedShape16;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/downloads': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['RunningDownloadsResponse'];
          };
        };
        readonly '401': SharedShape8;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape18;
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
        readonly '401': SharedShape8;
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
        readonly '503': SharedShape12;
      };
    };
  };
  readonly '/v1/library/albums': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly artist_key?: string;
          readonly limit?: number;
          readonly offset?: number;
          readonly q?: string;
          readonly sort?: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListAlbumsResponse'];
          };
        };
        readonly '400': SharedShape19;
        readonly '401': SharedShape8;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/library/artists': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly limit?: number;
          readonly offset?: number;
          readonly q?: string;
          readonly sort?: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListArtistsResponse'];
          };
        };
        readonly '400': SharedShape19;
        readonly '401': SharedShape8;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/playback/lyrics': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly kind: string;
          readonly subtitle?: string;
          readonly title: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['LyricsResponseDTO'];
          };
        };
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'playback.invalid_lyrics_query';
            };
          };
        };
        readonly '401': SharedShape8;
        readonly '429': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'playback.lyrics_rate_limited' | 'auth.throttled';
            };
          };
        };
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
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
        readonly '401': SharedShape8;
        readonly '429': SharedShape20;
        readonly '500': SharedShape11;
        readonly '503': SharedShape21;
      };
    };
    readonly put: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['SaveQueueRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape3;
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
        readonly '401': SharedShape8;
        readonly '409': SharedShape22;
        readonly '413': SharedShape15;
        readonly '429': SharedShape20;
        readonly '500': SharedShape11;
        readonly '503': SharedShape21;
      };
    };
    readonly delete: {
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '401': SharedShape8;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape21;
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
        readonly '204': SharedShape3;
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
        readonly '401': SharedShape8;
        readonly '409': SharedShape22;
        readonly '413': SharedShape15;
        readonly '429': SharedShape20;
        readonly '500': SharedShape11;
        readonly '503': SharedShape21;
      };
    };
  };
  readonly '/v1/playlists': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly limit?: number;
          readonly offset?: number;
          readonly q?: string;
          readonly sort?: 'recent' | 'az';
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListPlaylistsResponse'];
          };
        };
        readonly '400': SharedShape19;
        readonly '401': SharedShape8;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
    readonly post: {
      readonly parameters: {
        readonly header?: {
          readonly 'Idempotency-Key'?: string;
        };
      };
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['CreatePlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape23;
        readonly '201': SharedShape23;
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
        readonly '401': SharedShape8;
        readonly '413': SharedShape15;
        readonly '429': SharedShape24;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}': {
    readonly get: {
      readonly parameters: SharedShape25;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['PlaylistDetailResponse'];
          };
        };
        readonly '400': SharedShape26;
        readonly '401': SharedShape8;
        readonly '404': SharedShape27;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
    readonly delete: {
      readonly parameters: SharedShape25;
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '400': SharedShape26;
        readonly '401': SharedShape8;
        readonly '404': SharedShape27;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
    readonly patch: {
      readonly parameters: SharedShape25;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['RenamePlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '200': SharedShape23;
        readonly '400': SharedShape28;
        readonly '401': SharedShape8;
        readonly '404': SharedShape27;
        readonly '413': SharedShape15;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}/tracks': {
    readonly post: {
      readonly parameters: SharedShape25;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['AddTrackToPlaylistRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape3;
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
        readonly '401': SharedShape8;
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
                | 'catalog.track_already_in_playlist'
                | 'library.track_already_in_playlist';
            };
          };
        };
        readonly '413': SharedShape15;
        readonly '429': SharedShape24;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
    readonly delete: {
      readonly parameters: SharedShape25;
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
        readonly '401': SharedShape8;
        readonly '404': SharedShape27;
        readonly '413': SharedShape15;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}/tracks/batch': {
    readonly post: {
      readonly parameters: SharedShape25;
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
        readonly '401': SharedShape8;
        readonly '404': SharedShape27;
        readonly '413': SharedShape15;
        readonly '429': SharedShape24;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/playlists/{playlistId}/tracks/reorder': {
    readonly patch: {
      readonly parameters: SharedShape25;
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['ReorderTracksRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '400': SharedShape28;
        readonly '401': SharedShape8;
        readonly '404': SharedShape27;
        readonly '413': SharedShape15;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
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
        readonly '204': SharedShape3;
        readonly '400': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'auth_failure.invalid_body';
            };
          };
        };
        readonly '413': SharedShape15;
        readonly '429': SharedShape29;
        readonly '500': SharedShape11;
        readonly '503': SharedShape30;
      };
    };
  };
  readonly '/v1/public/telemetry/events': {
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['PublicClientEventRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '400': SharedShape31;
        readonly '413': SharedShape15;
        readonly '429': SharedShape29;
        readonly '500': SharedShape11;
        readonly '503': SharedShape30;
      };
    };
  };
  readonly '/v1/search': {
    readonly get: {
      readonly parameters: {
        readonly query: {
          readonly q: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['FindResponse'];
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
        readonly '401': SharedShape8;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '502': SharedShape33;
        readonly '503': SharedShape34;
        readonly '504': SharedShape35;
      };
    };
  };
  readonly '/v1/search/albums/{album}': {
    readonly get: {
      readonly parameters: {
        readonly path: {
          readonly album: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['AlbumPageResponse'];
          };
        };
        readonly '400': SharedShape36;
        readonly '401': SharedShape8;
        readonly '404': SharedShape37;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '502': SharedShape33;
        readonly '503': SharedShape34;
        readonly '504': SharedShape35;
      };
    };
  };
  readonly '/v1/search/artists/{channel}': {
    readonly get: {
      readonly parameters: {
        readonly path: SharedShape38;
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ArtistPageResponse'];
          };
        };
        readonly '400': SharedShape36;
        readonly '401': SharedShape8;
        readonly '404': SharedShape37;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '502': SharedShape33;
        readonly '503': SharedShape34;
        readonly '504': SharedShape35;
      };
    };
  };
  readonly '/v1/search/artists/{channel}/unreleased': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly limit?: number;
          readonly q?: string;
        };
        readonly path: SharedShape38;
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['UnreleasedPageResponse'];
          };
        };
        readonly '400': SharedShape36;
        readonly '401': SharedShape8;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape18;
      };
    };
  };
  readonly '/v1/search/events': {
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['DiscoveryEventRequest'];
        };
      };
      readonly responses: SharedShape39;
    };
  };
  readonly '/v1/search/favorites': {
    readonly get: {
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['FavoritesResponse'];
          };
        };
        readonly '401': SharedShape8;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
    readonly put: {
      readonly requestBody: SharedShape40;
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['FavoriteDTO'];
          };
        };
        readonly '400': SharedShape41;
        readonly '401': SharedShape8;
        readonly '409': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/problem+json': components['schemas']['Problem'] & {
              readonly code?: 'discovery.favorites_full' | 'search.favorites_full';
            };
          };
        };
        readonly '413': SharedShape15;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
    readonly delete: {
      readonly requestBody: SharedShape40;
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '400': SharedShape41;
        readonly '401': SharedShape8;
        readonly '413': SharedShape15;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
  };
  readonly '/v1/search/history': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly limit?: number;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['SearchHistoryResponse'];
          };
        };
        readonly '400': SharedShape36;
        readonly '401': SharedShape8;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
    readonly post: {
      readonly requestBody: {
        readonly content: {
          readonly 'application/json': components['schemas']['RecordSearchHistoryRequest'];
        };
      };
      readonly responses: {
        readonly '204': SharedShape3;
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
        readonly '401': SharedShape8;
        readonly '413': SharedShape15;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
    readonly delete: {
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '401': SharedShape8;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape12;
      };
    };
  };
  readonly '/v1/search/unreleased': {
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
            readonly 'application/json': components['schemas']['UnreleasedHitsResponse'];
          };
        };
        readonly '400': SharedShape36;
        readonly '401': SharedShape8;
        readonly '429': SharedShape32;
        readonly '500': SharedShape11;
        readonly '503': SharedShape18;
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
      readonly responses: SharedShape39;
    };
  };
  readonly '/v1/tracks': {
    readonly get: {
      readonly parameters: {
        readonly query?: {
          readonly album_key?: string;
          readonly artist_key?: string;
          readonly limit?: number;
          readonly offset?: number;
          readonly q?: string;
          readonly sort?: string;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['ListTracksResponse'];
          };
        };
        readonly '400': SharedShape19;
        readonly '401': SharedShape8;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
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
        readonly '401': SharedShape8;
        readonly '413': SharedShape15;
        readonly '429': SharedShape24;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/tracks/featured-backfill': {
    readonly post: {
      readonly parameters: {
        readonly query?: {
          readonly limit?: number;
          readonly offset?: number;
        };
      };
      readonly responses: {
        readonly '200': {
          readonly headers: Record<string, unknown>;
          readonly content: {
            readonly 'application/json': components['schemas']['BackfillFeaturedResponse'];
          };
        };
        readonly '400': SharedShape19;
        readonly '401': SharedShape8;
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
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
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
        readonly '401': SharedShape8;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/tracks/{trackId}': {
    readonly delete: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '204': SharedShape3;
        readonly '400': SharedShape26;
        readonly '401': SharedShape8;
        readonly '404': SharedShape44;
        readonly '429': SharedShape10;
        readonly '500': SharedShape45;
        readonly '503': SharedShape17;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/audio': {
    readonly get: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '200': SharedShape46;
        readonly '206': SharedShape46;
        readonly '400': SharedShape26;
        readonly '401': SharedShape8;
        readonly '404': SharedShape47;
        readonly '429': SharedShape16;
        readonly '500': SharedShape45;
        readonly '503': SharedShape48;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/audio/recover': {
    readonly post: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '202': SharedShape3;
        readonly '400': SharedShape26;
        readonly '401': SharedShape8;
        readonly '404': SharedShape47;
        readonly '429': SharedShape16;
        readonly '500': SharedShape45;
        readonly '503': SharedShape48;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/reacquire': {
    readonly post: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '202': SharedShape3;
        readonly '400': SharedShape49;
        readonly '401': SharedShape8;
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
        readonly '500': SharedShape11;
        readonly '503': SharedShape51;
      };
    };
  };
  readonly '/v1/tracks/{trackId}/retry': {
    readonly post: {
      readonly parameters: SharedShape43;
      readonly responses: {
        readonly '202': SharedShape3;
        readonly '400': SharedShape49;
        readonly '401': SharedShape8;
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
        readonly '500': SharedShape11;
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
        readonly '400': SharedShape26;
        readonly '401': SharedShape8;
        readonly '404': SharedShape44;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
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
        readonly '204': SharedShape3;
        readonly '400': SharedShape28;
        readonly '401': SharedShape8;
        readonly '404': SharedShape44;
        readonly '413': SharedShape15;
        readonly '429': SharedShape10;
        readonly '500': SharedShape11;
        readonly '503': SharedShape17;
      };
    };
  };
}
export interface components {
  readonly schemas: {
    readonly AcquisitionFactsResponse: {
      readonly completed_at: string;
      readonly download_ms?: null | number;
      readonly elapsed_ms: number;
      readonly measured_seconds?: null | number;
      readonly queue_wait_ms?: null | number;
      readonly search_ms?: null | number;
      readonly select_ms?: null | number;
      readonly source_codec?: null | string;
      readonly source_kbps?: null | number;
      readonly store_ms?: null | number;
      readonly stored_bytes?: null | number;
      readonly tag_ms?: null | number;
      readonly target_seconds?: null | number;
      readonly update_track_ms?: null | number;
      readonly verify_ms?: null | number;
    };
    readonly AcquisitionJobDTO: {
      readonly album?: string;
      readonly artist?: string;
      readonly elapsed_ms: number;
      readonly provenance?: string;
      readonly reason?: string;
      readonly scheduled_at: string;
      readonly source?: string;
      readonly source_url?: string;
      readonly stage?: components['schemas']['AcquisitionStage'];
      readonly state: components['schemas']['AcquisitionJobState'];
      readonly title?: string;
      readonly track_id: string;
    };
    readonly AcquisitionJobState:
      | 'queued'
      | 'running'
      | 'succeeded'
      | 'failed'
      | 'cancelled'
      | 'retrying'
      | 'kept';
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
    readonly AcquisitionStatusName: 'pending' | 'ready' | 'failed';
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
    readonly AlbumDTO: {
      readonly artists: readonly string[];
      readonly copyright?: string;
      readonly explicit: boolean;
      readonly favorite_key: string;
      readonly genres: readonly string[];
      readonly identity_key: string;
      readonly image_url?: string;
      readonly label?: string;
      readonly rating?: components['schemas']['AlbumRatingDTO'];
      readonly release_type?: components['schemas']['AlbumReleaseType'];
      readonly sources: readonly components['schemas']['ProviderLink'][];
      readonly title: string;
      readonly year?: number;
    };
    readonly AlbumGroupDTO: {
      readonly album: string;
      readonly artist: string;
      readonly artwork_url: null | string;
      readonly identity_key: string;
      readonly key: string;
      readonly most_recent_added_at: string;
      readonly track_count: number;
      readonly year: null | number;
    };
    readonly AlbumPageResponse: {
      readonly album: components['schemas']['AlbumDTO'];
      readonly tracks: readonly components['schemas']['AlbumTrackDTO'][];
    };
    readonly AlbumRatingDTO: SharedShape53;
    readonly AlbumReleaseType: 'album' | 'ep' | 'single' | 'live' | 'compilation';
    readonly AlbumTrackDTO: {
      readonly artists: readonly string[];
      readonly duration_seconds?: number;
      readonly explicit: boolean;
      readonly owned?: components['schemas']['OwnedTrackDTO'];
      readonly sources: readonly components['schemas']['ProviderLink'][];
      readonly title: string;
      readonly track_number?: number;
    };
    readonly ArtistAboutDTO: {
      readonly area?: string;
      readonly audience?: string;
      readonly description?: string;
      readonly genres: readonly string[];
      readonly image_url?: string;
      readonly rating?: components['schemas']['ArtistRatingDTO'];
      readonly views?: number;
    };
    readonly ArtistGroupDTO: {
      readonly artist: string;
      readonly artwork_url: null | string;
      readonly identity_key: string;
      readonly key: string;
      readonly most_recent_added_at: string;
      readonly track_count: number;
    };
    readonly ArtistPageResponse: {
      readonly artist: components['schemas']['ArtistAboutDTO'];
      readonly partial: readonly components['schemas']['ArtistSectionKind'][];
      readonly sections: readonly components['schemas']['ArtistSectionDTO'][];
    };
    readonly ArtistRatingDTO: SharedShape53;
    readonly ArtistSectionDTO: {
      readonly items: readonly components['schemas']['FoundItemDTO'][];
      readonly kind: components['schemas']['ArtistSectionKind'];
    };
    readonly ArtistSectionKind:
      | 'top_songs'
      | 'albums'
      | 'eps'
      | 'singles'
      | 'live'
      | 'compilations'
      | 'appears_on'
      | 'fans_also_like';
    readonly AudioLinkDTO: SharedShape54;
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
    readonly BucketCountStats: SharedShape55;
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
    readonly ClientEventPayload: Record<string, unknown> | null;
    readonly ClientEventRequest: {
      readonly client_occurred_at?: string;
      readonly correlation_id?: string;
      readonly event_id?: null | string;
      readonly payload?: components['schemas']['ClientEventPayload'];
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
      | 'play_start'
      | 'signin_submitted'
      | 'session_established'
      | 'oauth_started'
      | 'oauth_returned'
      | 'oauth_finished'
      | 'signup_submitted'
      | 'signup_result'
      | 'mail_request_sent'
      | 'mail_handoff_reported'
      | 'recover_submitted'
      | 'check_email_notice_shown'
      | 'auth_link_opened'
      | 'link_outcome_shown'
      | 'password_submitted'
      | 'password_updated'
      | 'others_revoke_finished'
      | 'app_opened'
      | 'session_resolved'
      | 'refresh_started'
      | 'refresh_done'
      | 'refresh_failed'
      | 'session_state'
      | 'signout_confirmed'
      | 'signed_out_screen_shown'
      | 'signout_finished'
      | 'process_started'
      | 'app_usable'
      | 'first_frame'
      | 'app_foregrounded'
      | 'app_backgrounded'
      | 'nav_tapped'
      | 'screen_content_visible'
      | 'page_hidden'
      | 'foreground_hour_counted'
      | 'animation_sampled'
      | 'session_started'
      | 'session_ended'
      | 'user_day_ended'
      | 'play_requested'
      | 'audio_audible'
      | 'track_ended'
      | 'track_left'
      | 'queue_restored'
      | 'clear_history_confirmed'
      | 'history_clear_finished'
      | 'search_history_read'
      | 'backfill_tapped'
      | 'backfill_finished'
      | 'remove_downloads_confirmed'
      | 'remove_result_shown'
      | 'track_save_requested'
      | 'track_playable'
      | 'acquire_finished'
      | 'retry_tapped'
      | 'download_bar_shows_track_name'
      | 'server_state_changed'
      | 'status_shown'
      | 'library_opened'
      | 'library_first_page_shown'
      | 'list_end_near'
      | 'next_page_shown'
      | 'track_row_shown'
      | 'playlist_change_requested'
      | 'playlist_change_finished'
      | 'selection_action_confirmed'
      | 'selection_action_finished'
      | 'save_requested'
      | 'save_ready'
      | 'save_finished'
      | 'save_state_shown'
      | 'saved_list_shown'
      | 'saved_verified'
      | 'storage_shown'
      | 'remove_requested'
      | 'remove_finished'
      | 'action_performed';
    readonly CoverageChannelDTO: {
      readonly channel: components['schemas']['CoverageChannelName'];
      readonly event_types: number;
      readonly events: number;
    };
    readonly CoverageChannelName: 'client_events' | 'search_events' | 'open_client_events';
    readonly CoveragePlatformDTO: {
      readonly channels: readonly components['schemas']['CoverageChannelDTO'][];
      readonly events_total: number;
      readonly platform: components['schemas']['CoveragePlatformName'];
      readonly refusals: components['schemas']['CoverageRefusalsDTO'];
      readonly refusals_total: number;
    };
    readonly CoveragePlatformName: 'web' | 'ios' | 'synthetic' | 'server' | 'other';
    readonly CoverageRefusalsDTO: {
      readonly invalid: number;
      readonly rate_limited: number;
      readonly rejected: number;
      readonly too_large: number;
      readonly unauthorized: number;
      readonly unavailable: number;
    };
    readonly CoverageResponse: {
      readonly platforms: readonly components['schemas']['CoveragePlatformDTO'][];
      readonly query_ms: number;
      readonly since: string;
      readonly until: string;
      readonly window_hours: number;
    };
    readonly CreatePlaylistRequest: SharedShape56;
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
      readonly acquisition_status: components['schemas']['AcquisitionStatusName'];
      readonly artist: string;
      readonly artwork_url: null | string;
      readonly duration_seconds: null | number;
      readonly id: string;
      readonly title: string;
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
    readonly DiscoveryEventRequest: {
      readonly client_occurred_at?: string;
      readonly correlation_id?: string;
      readonly event_id?: string;
      readonly payload?: components['schemas']['EventPayloadDTO'];
      readonly query_norm?: string;
      readonly search_id?: string;
      readonly type?: components['schemas']['EventTypeName'];
    };
    readonly EmptyBody: Record<string, never>;
    readonly ErrorBody: {
      readonly code: number;
      readonly error_code: components['schemas']['Kind'];
      readonly msg: string;
      readonly weak_password?: components['schemas']['WeakPassword'];
    };
    readonly ErrorCodeKinds: {
      readonly 'acquisition.cooldown_active': 'rate_limited';
      readonly 'acquisition.job_in_flight': 'conflict';
      readonly 'acquisition.paused': 'unavailable';
      readonly 'acquisition.rate_limited': 'rate_limited';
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
      readonly 'discovery.content_unserved': 'not_found';
      readonly 'discovery.favorites_full': 'conflict';
      readonly 'discovery.invalid_body': 'invalid';
      readonly 'discovery.invalid_event': 'invalid';
      readonly 'discovery.invalid_event_type': 'invalid';
      readonly 'discovery.invalid_favorite': 'invalid';
      readonly 'discovery.invalid_kind': 'invalid';
      readonly 'discovery.invalid_param': 'invalid';
      readonly 'discovery.provider_error': 'upstream_failed';
      readonly 'discovery.provider_rate_limited': 'unavailable';
      readonly 'discovery.provider_timeout': 'timeout';
      readonly 'discovery.q_required': 'invalid';
      readonly 'discovery.rate_limited': 'rate_limited';
      readonly 'download.cooldown_active': 'rate_limited';
      readonly 'download.job_in_flight': 'conflict';
      readonly 'download.paused': 'unavailable';
      readonly 'download.rate_limited': 'rate_limited';
      readonly 'download.reacquire_not_ready': 'conflict';
      readonly 'download.retry_not_failed': 'conflict';
      readonly 'download.shutting_down': 'unavailable';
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
      readonly 'observe.invalid_window_days': 'invalid';
      readonly 'observe.principal_required': 'forbidden';
      readonly 'observe.stream_subscriber_limit': 'rate_limited';
      readonly 'observe.stream_unavailable': 'unavailable';
      readonly 'observe.streaming_unsupported': 'internal';
      readonly 'playback.current_idx_out_of_range': 'invalid';
      readonly 'playback.current_track_id_missing': 'invalid';
      readonly 'playback.invalid_lyrics_query': 'invalid';
      readonly 'playback.lyrics_rate_limited': 'rate_limited';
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
      readonly 'search.content_unserved': 'not_found';
      readonly 'search.favorites_full': 'conflict';
      readonly 'search.invalid_body': 'invalid';
      readonly 'search.invalid_event': 'invalid';
      readonly 'search.invalid_event_type': 'invalid';
      readonly 'search.invalid_favorite': 'invalid';
      readonly 'search.invalid_kind': 'invalid';
      readonly 'search.invalid_param': 'invalid';
      readonly 'search.provider_error': 'upstream_failed';
      readonly 'search.provider_rate_limited': 'unavailable';
      readonly 'search.provider_timeout': 'timeout';
      readonly 'search.q_required': 'invalid';
      readonly 'search.rate_limited': 'rate_limited';
      readonly 'service.unavailable': 'unavailable';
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
      readonly state: components['schemas']['State'];
    };
    readonly EventPayloadDTO:
      | ({
          readonly dwell_ms?: number;
          readonly result_signature?: string;
          readonly session_id?: string;
          readonly tail_noise_top5?: number;
          readonly zero_result?: boolean;
        } & Record<string, unknown>)
      | null;
    readonly EventTypeName:
      | 'acquire_finished'
      | 'action_performed'
      | 'add_tapped'
      | 'animation_sampled'
      | 'app_backgrounded'
      | 'app_foregrounded'
      | 'app_opened'
      | 'app_usable'
      | 'audio_audible'
      | 'auth_link_opened'
      | 'backfill_finished'
      | 'backfill_tapped'
      | 'check_email_notice_shown'
      | 'clear_history_confirmed'
      | 'client_error'
      | 'completed'
      | 'detail_left'
      | 'detail_settled'
      | 'detail_shown'
      | 'download_bar_shows_track_name'
      | 'download_failed'
      | 'download_ui'
      | 'failure_shown'
      | 'first_frame'
      | 'foreground_hour_counted'
      | 'history_clear_finished'
      | 'library_add'
      | 'library_first_page_shown'
      | 'library_opened'
      | 'link_outcome_shown'
      | 'list_end_near'
      | 'mail_handoff_reported'
      | 'mail_request_sent'
      | 'nav_tapped'
      | 'next_page_shown'
      | 'oauth_finished'
      | 'oauth_returned'
      | 'oauth_started'
      | 'others_revoke_finished'
      | 'outbox_flush_failed'
      | 'page_hidden'
      | 'password_submitted'
      | 'password_updated'
      | 'play'
      | 'play_requested'
      | 'play_start'
      | 'playback_health'
      | 'playlist_change_finished'
      | 'playlist_change_requested'
      | 'process_started'
      | 'queue_restored'
      | 'recover_submitted'
      | 'refresh_done'
      | 'refresh_failed'
      | 'refresh_started'
      | 'remove_downloads_confirmed'
      | 'remove_finished'
      | 'remove_requested'
      | 'remove_result_shown'
      | 'result_clicked'
      | 'result_picked'
      | 'result_tapped'
      | 'results_shown'
      | 'retry_tapped'
      | 'row_shows_added'
      | 'save_finished'
      | 'save_ready'
      | 'save_requested'
      | 'save_state_shown'
      | 'saved_list_shown'
      | 'saved_verified'
      | 'screen_content_visible'
      | 'screen_view'
      | 'scrolled_to_end_of_page'
      | 'search_degraded'
      | 'search_detail_health'
      | 'search_ended'
      | 'search_failed'
      | 'search_history_read'
      | 'search_submitted'
      | 'selection_action_confirmed'
      | 'selection_action_finished'
      | 'server_state_changed'
      | 'session_ended'
      | 'session_established'
      | 'session_resolved'
      | 'session_started'
      | 'session_state'
      | 'signed_out_screen_shown'
      | 'signin_submitted'
      | 'signout_confirmed'
      | 'signout_finished'
      | 'signup_result'
      | 'signup_submitted'
      | 'skip'
      | 'sse_reconnect'
      | 'status_shown'
      | 'storage_shown'
      | 'track_created_response'
      | 'track_ended'
      | 'track_left'
      | 'track_playable'
      | 'track_row_shown'
      | 'track_save_requested'
      | 'user_action'
      | 'user_day_ended'
      | 'wrong_album'
      | 'acquisition_ui'
      | 'detail_health';
    readonly FavoriteDTO: {
      readonly external_id?: string;
      readonly image_url?: string;
      readonly key: string;
      readonly kind: components['schemas']['ResultKindName'];
      readonly provider?: components['schemas']['Provider'];
      readonly subtitle?: string;
      readonly title: string;
    };
    readonly FavoriteRequest: {
      readonly external_id?: string;
      readonly image_url?: string;
      readonly kind?: string;
      readonly provider?: components['schemas']['Provider'];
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
    readonly FindResponse: {
      readonly query: string;
      readonly search_id: string;
      readonly sections: readonly components['schemas']['FindSectionDTO'][];
      readonly top_result?: components['schemas']['FoundItemDTO'];
    };
    readonly FindSectionDTO: {
      readonly has_more: boolean;
      readonly items: readonly components['schemas']['FoundItemDTO'][];
      readonly kind: components['schemas']['ResultKindName'];
    };
    readonly FoundItemDTO: {
      readonly album?: string;
      readonly artists: readonly string[];
      readonly duration_seconds?: number;
      readonly explicit: boolean;
      readonly favorite_key: string;
      readonly identity_key: string;
      readonly image_url?: string;
      readonly kind: components['schemas']['ResultKindName'];
      readonly owned?: components['schemas']['OwnedTrackDTO'];
      readonly sources: readonly components['schemas']['ProviderLink'][];
      readonly title: string;
      readonly year?: number;
    };
    readonly HealthResponse: {
      readonly auth: string;
      readonly db: string;
      readonly detail: components['schemas']['DependencyDetailDTO'];
      readonly goroutines: number;
      readonly heap_mb: number;
      readonly redis: string;
    };
    readonly IdentityBody: {
      readonly created_at?: null | string;
      readonly email?: string;
      readonly id: string;
      readonly identity_data?: components['schemas']['MetadataBody'];
      readonly identity_id?: null | string;
      readonly last_sign_in_at: null | string;
      readonly provider: components['schemas']['IdentityProviderName'];
      readonly updated_at?: null | string;
      readonly user_id?: string;
    };
    readonly IdentityProviderName: 'email' | 'google';
    readonly JwkBody: {
      readonly alg: string;
      readonly key_ops: readonly string[];
      readonly kid: string;
      readonly kty: string;
      readonly use: string;
    };
    readonly JwksBody: {
      readonly keys: readonly components['schemas']['JwkBody'][];
    };
    readonly Kind:
      | 'invalid_credentials'
      | 'email_not_confirmed'
      | 'user_already_exists'
      | 'weak_password'
      | 'validation_failed'
      | 'bad_json'
      | 'signup_disabled'
      | 'refresh_token_not_found'
      | 'refresh_token_already_used'
      | 'session_expired'
      | 'session_not_found'
      | 'flow_state_not_found'
      | 'flow_state_expired'
      | 'bad_code_verifier'
      | 'otp_expired'
      | 'user_not_found'
      | 'user_banned'
      | 'over_request_rate_limit'
      | 'over_email_send_rate_limit'
      | 'bad_jwt'
      | 'no_authorization'
      | 'same_password'
      | 'insufficient_aal'
      | 'bad_oauth_state'
      | 'bad_oauth_callback'
      | 'oauth_provider_not_supported'
      | 'email_exists'
      | 'unexpected_failure'
      | 'provider_email_needs_verification';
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
      readonly requestmetrics?: components['schemas']['RequestMetricsLiveDTO'];
    };
    readonly LyricsResponseDTO: {
      readonly copyright: string;
      readonly degraded: boolean;
      readonly plain: string;
      readonly synced_lines: readonly components['schemas']['SyncedLineDTO'][];
      readonly writers: readonly string[];
    };
    readonly MetadataBody: Record<string, unknown>;
    readonly OpenEventType:
      | 'failure_shown'
      | 'screen_view'
      | 'signin_submitted'
      | 'oauth_started'
      | 'oauth_returned'
      | 'oauth_finished'
      | 'signup_submitted'
      | 'signup_result'
      | 'mail_request_sent'
      | 'mail_handoff_reported'
      | 'recover_submitted'
      | 'check_email_notice_shown'
      | 'auth_link_opened'
      | 'link_outcome_shown'
      | 'password_submitted'
      | 'app_opened'
      | 'session_resolved'
      | 'signed_out_screen_shown'
      | 'process_started'
      | 'app_usable'
      | 'first_frame';
    readonly OwnedTrackDTO: {
      readonly status: components['schemas']['AcquisitionStatusName'];
      readonly track_id: string;
    };
    readonly PlaylistCreated: SharedShape57;
    readonly PlaylistCreatedFrame: {
      readonly data: components['schemas']['PlaylistCreated'];
      readonly event: 'playlist_created';
      readonly id: string;
    };
    readonly PlaylistDeleted: {
      readonly correlation_id?: string;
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
    readonly PlaylistRenamed: SharedShape57;
    readonly PlaylistRenamedFrame: {
      readonly data: components['schemas']['PlaylistRenamed'];
      readonly event: 'playlist_renamed';
      readonly id: string;
    };
    readonly PlaylistReordered: SharedShape58;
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
    readonly Provider:
      | 'unknown'
      | 'deezer'
      | 'musicbrainz'
      | 'soundcloud'
      | 'itunes'
      | 'theaudiodb'
      | 'discogs'
      | 'youtube'
      | 'applemusic'
      | 'spotify'
      | 'wikidata'
      | 'coverartarchive'
      | 'fanart'
      | 'genius'
      | 'ytmusic';
    readonly ProviderLink: SharedShape54;
    readonly ProviderOutcomesDTO: {
      readonly error: number;
      readonly ok: number;
      readonly quota: number;
    };
    readonly PublicClientEventRequest: {
      readonly client_occurred_at?: string;
      readonly correlation_id?: string;
      readonly event_id?: string;
      readonly payload?: components['schemas']['PublicEventPayload'];
      readonly type?: components['schemas']['OpenEventType'];
    };
    readonly PublicEventPayload: Record<string, string | number | boolean | null> | null;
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
      readonly repeat_mode: components['schemas']['RepeatModeName'];
      readonly shuffled: boolean;
      readonly source?: components['schemas']['QueueSourceDTO'];
      readonly source_id?: null | string;
      readonly track_ids: readonly string[];
    };
    readonly RecordSearchHistoryRequest: {
      readonly query?: string;
    };
    readonly RecoverRequest: {
      readonly code_challenge?: string;
      readonly code_challenge_method?: string;
      readonly email?: string;
    };
    readonly RemoveTracksFromPlaylistRequest: SharedShape52;
    readonly RemoveTracksFromPlaylistResponse: {
      readonly removed: number;
    };
    readonly RenamePlaylistRequest: SharedShape56;
    readonly ReorderTracksRequest: SharedShape52;
    readonly RepeatModeName: 'off' | 'all' | 'one';
    readonly RequestMetricsLiveDTO: {
      readonly flush_carried_rows: number;
      readonly store_add_ms: components['schemas']['RequestMetricsStoreCallTimesDTO'];
      readonly store_calls_total: Record<string, number> | null;
      readonly store_counts_ms: components['schemas']['RequestMetricsStoreCallTimesDTO'];
    };
    readonly RequestMetricsStoreBucketDTO: SharedShape55;
    readonly RequestMetricsStoreCallTimesDTO: {
      readonly buckets: readonly components['schemas']['RequestMetricsStoreBucketDTO'][];
      readonly count: number;
      readonly sum_ms: number;
    };
    readonly ResolveAudioURLsRequest: {
      readonly track_ids?: readonly string[];
    };
    readonly ResolveAudioURLsResponse: {
      readonly prefetch_enabled: boolean;
      readonly urls: readonly components['schemas']['AudioURLDTO'][];
    };
    readonly ResultKindName: 'unknown' | 'artist' | 'album' | 'track' | 'playlist';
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
    readonly RunningDownloadResponse: {
      readonly artist: string;
      readonly stage?: components['schemas']['AcquisitionStage'];
      readonly title: string;
      readonly track_id: components['schemas']['UUID'];
    };
    readonly RunningDownloadsResponse: {
      readonly has_more: boolean;
      readonly items: readonly components['schemas']['RunningDownloadResponse'][];
      readonly total: number;
    };
    readonly SLOStatusText: 'ok' | 'burning' | 'pending-events' | 'not-evaluating' | 'stale';
    readonly SLOTier: 'headline' | 'diagnostic' | 'aspirational';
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
      readonly source?: components['schemas']['QueueSourceRequest'];
      readonly source_id?: string;
      readonly track_ids?: readonly string[];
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
    readonly SetTrackNumberRequest: {
      readonly track_number?: number;
    };
    readonly SignUpRequest: {
      readonly code_challenge?: string;
      readonly code_challenge_method?: string;
      readonly data?: SharedShape59;
      readonly email?: string;
      readonly password?: string;
    };
    readonly SignUpResponse: components['schemas']['TokenBody'] | components['schemas']['UserBody'];
    readonly SloStatusDTO: {
      readonly attainment: null | number;
      readonly budget_remaining: null | number;
      readonly burn_1h: number;
      readonly burn_24h: number;
      readonly evaluated_at_ms: number;
      readonly feature: string;
      readonly good: number;
      readonly name: string;
      readonly status: components['schemas']['SLOStatusText'];
      readonly target: number;
      readonly tier: components['schemas']['SLOTier'];
      readonly total: number;
      readonly window_days: number;
    };
    readonly SlosResponse: {
      readonly evaluating: boolean;
      readonly last_live_ms: number;
      readonly last_rollup_ms: number;
      readonly live_cadence_lowered: boolean;
      readonly live_interval_seconds: number;
      readonly slos: readonly components['schemas']['SloStatusDTO'][];
      readonly slowest_live_query: string;
      readonly slowest_live_query_ms: number;
    };
    readonly State: 'disabled' | 'no_data' | 'ok' | 'regression' | 'error';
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
    readonly TokenBody: {
      readonly access_token: string;
      readonly expires_at: number;
      readonly expires_in: number;
      readonly provider_refresh_token?: string;
      readonly provider_token?: string;
      readonly refresh_token?: string;
      readonly token_type: components['schemas']['TokenTypeName'];
      readonly user: components['schemas']['UserBody'];
      readonly weak_password?: components['schemas']['WeakPassword'];
    };
    readonly TokenRequest: {
      readonly auth_code?: string;
      readonly code_verifier?: string;
      readonly email?: string;
      readonly password?: string;
      readonly refresh_token?: string;
    };
    readonly TokenTypeName: 'bearer';
    readonly TrackAcquisitionCompleted: {
      readonly attempt?: number;
      readonly audio_ref?: string;
      readonly correlation_id?: string;
      readonly track_id: string;
    };
    readonly TrackAcquisitionCompletedFrame: {
      readonly data: components['schemas']['TrackAcquisitionCompleted'];
      readonly event: 'track_acquisition_completed';
      readonly id: string;
    };
    readonly TrackAcquisitionFailed: SharedShape60;
    readonly TrackAcquisitionFailedFrame: {
      readonly data: components['schemas']['TrackAcquisitionFailed'];
      readonly event: 'track_acquisition_failed';
      readonly id: string;
    };
    readonly TrackAcquisitionProgress: {
      readonly artist: string;
      readonly correlation_id?: string;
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
      readonly attempt?: number;
      readonly correlation_id?: string;
      readonly title: string;
      readonly track_id: string;
    };
    readonly TrackAcquisitionStartedFrame: {
      readonly data: components['schemas']['TrackAcquisitionStarted'];
      readonly event: 'track_acquisition_started';
      readonly id: string;
    };
    readonly TrackAddedToLibraryData: components['schemas']['TrackDTO'] & SharedShape61;
    readonly TrackAddedToLibraryFrame: {
      readonly data: components['schemas']['TrackAddedToLibraryData'];
      readonly event: 'track_added_to_library';
      readonly id: string;
    };
    readonly TrackAddedToPlaylist: SharedShape62;
    readonly TrackAddedToPlaylistFrame: {
      readonly data: components['schemas']['TrackAddedToPlaylist'];
      readonly event: 'track_added_to_playlist';
      readonly id: string;
    };
    readonly TrackDTO: {
      readonly acquisition_status: components['schemas']['AcquisitionStatusName'];
      readonly added_at: string;
      readonly album: null | string;
      readonly album_artist?: null | string;
      readonly album_identity_key?: null | string;
      readonly artist: string;
      readonly artist_identity_key?: string;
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
    readonly TrackDeleted: SharedShape61;
    readonly TrackDeletedFrame: {
      readonly data: components['schemas']['TrackDeleted'];
      readonly event: 'track_deleted';
      readonly id: string;
    };
    readonly TrackRemovedFromPlaylist: SharedShape62;
    readonly TrackRemovedFromPlaylistFrame: {
      readonly data: components['schemas']['TrackRemovedFromPlaylist'];
      readonly event: 'track_removed_from_playlist';
      readonly id: string;
    };
    readonly TrackReplaceFailed: SharedShape60;
    readonly TrackReplaceFailedFrame: {
      readonly data: components['schemas']['TrackReplaceFailed'];
      readonly event: 'track_replace_failed';
      readonly id: string;
    };
    readonly TrackStatusResponse: {
      readonly acquisition_status: components['schemas']['AcquisitionStatusName'];
      readonly attempt?: number;
      readonly failure_reason?: null | string;
      readonly id: components['schemas']['UUID'];
      readonly is_running?: boolean;
      readonly server_facts?: components['schemas']['AcquisitionFactsResponse'];
    };
    readonly TracksAddedToPlaylist: SharedShape58;
    readonly TracksAddedToPlaylistFrame: {
      readonly data: components['schemas']['TracksAddedToPlaylist'];
      readonly event: 'tracks_added_to_playlist';
      readonly id: string;
    };
    readonly TracksRemovedFromPlaylist: SharedShape58;
    readonly TracksRemovedFromPlaylistFrame: {
      readonly data: components['schemas']['TracksRemovedFromPlaylist'];
      readonly event: 'tracks_removed_from_playlist';
      readonly id: string;
    };
    readonly UUID: string;
    readonly UnreleasedHitsResponse: {
      readonly items: readonly components['schemas']['UnreleasedSongDTO'][];
    };
    readonly UnreleasedPageResponse: {
      readonly count: number;
      readonly items: readonly components['schemas']['UnreleasedSongDTO'][];
      readonly pending: boolean;
    };
    readonly UnreleasedSongDTO: {
      readonly artist_name?: string;
      readonly audio_links: readonly components['schemas']['AudioLinkDTO'][];
      readonly best_version_title: string;
      readonly cover_url?: string;
      readonly genius_url?: string;
      readonly has_media: boolean;
      readonly identity_key: string;
      readonly off_streaming: boolean;
      readonly open_host?: string;
      readonly open_url?: string;
      readonly owned?: components['schemas']['OwnedTrackDTO'];
      readonly quality?: string;
      readonly release_date?: string;
      readonly title: string;
      readonly versions: readonly components['schemas']['UnreleasedSongVersion'][];
    };
    readonly UnreleasedSongVersion: {
      readonly audio_links: readonly components['schemas']['AudioLinkDTO'][];
      readonly label?: string;
      readonly open_host?: string;
      readonly open_url?: string;
      readonly quality?: string;
      readonly title: string;
    };
    readonly UpdateUserRequest: {
      readonly data?: SharedShape59;
      readonly email?: string;
      readonly password?: null | string;
    };
    readonly UserBody: {
      readonly app_metadata: SharedShape59;
      readonly aud: string;
      readonly confirmation_sent_at?: null | string;
      readonly confirmed_at: null | string;
      readonly created_at: string;
      readonly email: string;
      readonly email_confirmed_at: null | string;
      readonly id: string;
      readonly identities: readonly components['schemas']['IdentityBody'][];
      readonly is_anonymous: boolean;
      readonly last_sign_in_at: null | string;
      readonly phone: string;
      readonly recovery_sent_at?: null | string;
      readonly role: string;
      readonly updated_at: string;
      readonly user_metadata: SharedShape59;
    };
    readonly VerifyRequest: {
      readonly email?: string;
      readonly redirect_to?: string;
      readonly token?: string;
      readonly token_hash?: string;
      readonly type?: components['schemas']['VerifyTypeName'];
    };
    readonly VerifyTypeName: SharedShape7;
    readonly WeakPassword: {
      readonly reasons: readonly string[];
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
    readonly 'application/json': components['schemas']['ErrorBody'];
  };
}
interface SharedShape3 {
  readonly headers: Record<string, unknown>;
}
interface SharedShape2 {
  readonly '302': SharedShape3;
  readonly '400': SharedShape1;
  readonly '503': SharedShape1;
}
interface SharedShape4 {
  readonly query?: {
    readonly redirect_to?: string;
  };
}
interface SharedShape5 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/json': components['schemas']['TokenBody'];
  };
}
interface SharedShape6 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/json': components['schemas']['UserBody'];
  };
}
type SharedShape7 = 'signup' | 'recovery' | 'email';
interface SharedShape8 {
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
interface SharedShape9 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'observe.principal_required';
    };
  };
}
interface SharedShape10 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'auth.throttled';
    };
  };
}
interface SharedShape11 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'internal';
    };
  };
}
interface SharedShape12 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'auth.unavailable' | 'service.unavailable';
    };
  };
}
interface SharedShape13 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'observe.stream_subscriber_limit' | 'auth.throttled';
    };
  };
}
interface SharedShape14 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'internal' | 'observe.streaming_unsupported';
    };
  };
}
interface SharedShape15 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'request.too_large';
    };
  };
}
interface SharedShape16 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'catalog.audio_rate_limited'
        | 'library.audio_rate_limited'
        | 'auth.throttled';
    };
  };
}
interface SharedShape17 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'catalog.temporarily_unavailable'
        | 'library.temporarily_unavailable'
        | 'auth.unavailable'
        | 'service.unavailable';
    };
  };
}
interface SharedShape18 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'service.unavailable' | 'auth.unavailable';
    };
  };
}
interface SharedShape19 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'catalog.validation_error' | 'library.validation_error';
    };
  };
}
interface SharedShape20 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'playback.rate_limited' | 'auth.throttled';
    };
  };
}
interface SharedShape21 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'playback.unavailable' | 'auth.unavailable' | 'service.unavailable';
    };
  };
}
interface SharedShape22 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
    };
  };
}
interface SharedShape23 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/json': components['schemas']['PlaylistResponse'];
  };
}
interface SharedShape24 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'catalog.write_rate_limited'
        | 'library.write_rate_limited'
        | 'auth.throttled';
    };
  };
}
interface SharedShape25 {
  readonly path: {
    readonly playlistId: string;
  };
}
interface SharedShape26 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'request.invalid_id';
    };
  };
}
interface SharedShape27 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'catalog.playlist_not_found' | 'library.playlist_not_found';
    };
  };
}
interface SharedShape28 {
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
interface SharedShape29 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.rate_limited' | 'search.rate_limited';
    };
  };
}
interface SharedShape30 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'service.unavailable';
    };
  };
}
interface SharedShape31 {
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
}
interface SharedShape32 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.rate_limited' | 'search.rate_limited' | 'auth.throttled';
    };
  };
}
interface SharedShape33 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.provider_error' | 'search.provider_error';
    };
  };
}
interface SharedShape34 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'discovery.provider_rate_limited'
        | 'search.provider_rate_limited'
        | 'auth.unavailable'
        | 'service.unavailable';
    };
  };
}
interface SharedShape35 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.provider_timeout' | 'search.provider_timeout';
    };
  };
}
interface SharedShape36 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.invalid_param' | 'search.invalid_param';
    };
  };
}
interface SharedShape37 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?: 'discovery.content_unserved' | 'search.content_unserved';
    };
  };
}
interface SharedShape38 {
  readonly channel: string;
}
interface SharedShape39 {
  readonly '204': SharedShape3;
  readonly '400': SharedShape31;
  readonly '401': SharedShape8;
  readonly '413': SharedShape15;
  readonly '429': SharedShape32;
  readonly '500': SharedShape11;
  readonly '503': SharedShape12;
}
interface SharedShape40 {
  readonly content: {
    readonly 'application/json': components['schemas']['FavoriteRequest'];
  };
}
interface SharedShape41 {
  readonly headers: Record<string, unknown>;
  readonly content: {
    readonly 'application/problem+json': components['schemas']['Problem'] & {
      readonly code?:
        | 'discovery.invalid_body'
        | 'search.invalid_body'
        | 'discovery.invalid_kind'
        | 'search.invalid_kind'
        | 'discovery.invalid_favorite'
        | 'search.invalid_favorite';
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
        | 'auth.unavailable'
        | 'service.unavailable';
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
      readonly code?:
        | 'acquisition.cooldown_active'
        | 'download.cooldown_active'
        | 'acquisition.rate_limited'
        | 'download.rate_limited'
        | 'auth.throttled';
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
        | 'auth.unavailable'
        | 'service.unavailable';
    };
  };
}
interface SharedShape52 {
  readonly track_ids?: readonly components['schemas']['UUID'][];
}
interface SharedShape53 {
  readonly value: number;
  readonly votes: number;
}
interface SharedShape54 {
  readonly external_id: string;
  readonly provider: components['schemas']['Provider'];
  readonly url: string;
}
interface SharedShape55 {
  readonly count: number;
  readonly le_ms: string;
}
interface SharedShape56 {
  readonly name?: string;
}
interface SharedShape57 {
  readonly correlation_id?: string;
  readonly name: string;
  readonly playlist_id: string;
}
interface SharedShape58 {
  readonly correlation_id?: string;
  readonly playlist_id: string;
  readonly track_ids: readonly string[];
}
type SharedShape59 = null | components['schemas']['MetadataBody'];
interface SharedShape60 {
  readonly attempt?: number;
  readonly correlation_id?: string;
  readonly reason: string;
  readonly track_id: string;
}
interface SharedShape61 {
  readonly correlation_id?: string;
  readonly track_id: string;
}
interface SharedShape62 {
  readonly correlation_id?: string;
  readonly playlist_id: string;
  readonly track_id: string;
}
