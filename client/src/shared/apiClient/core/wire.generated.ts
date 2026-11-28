export interface paths {
  '/v1/audio-urls': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/albums/{provider}/{externalId}/tracks': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          artist?: string;
          ids?: string;
          limit?: number;
          mbid?: string;
          title?: string;
        };
        header?: never;
        path: {
          provider: string;
          externalId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/artists/{provider}/{externalId}/albums': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          ids?: string;
          limit?: number;
        };
        header?: never;
        path: {
          provider: string;
          externalId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/artists/{provider}/{externalId}/content': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          albums_limit?: number;
          ids?: string;
          tracks_limit?: number;
        };
        header?: never;
        path: {
          provider: string;
          externalId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/artists/{provider}/{externalId}/top-tracks': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          ids?: string;
          limit?: number;
        };
        header?: never;
        path: {
          provider: string;
          externalId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/artists/{provider}/{externalId}/unreleased': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          ids?: string;
          name?: string;
        };
        header?: never;
        path: {
          provider: string;
          externalId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/enrichment': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query: {
          kind: string;
          mbid?: string;
          subtitle?: string;
          title?: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/enrichment/deezer': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query: {
          kind: string;
          subtitle?: string;
          title: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/events': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/favorites': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    post?: never;
    delete: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/lyrics': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query: {
          kind: string;
          subtitle?: string;
          title: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/search': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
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
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/search-history': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          limit?: number;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/suggest': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query: {
          limit?: number;
          q: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/tracks/{provider}/{externalId}/related': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          limit?: number;
        };
        header?: never;
        path: {
          provider: string;
          externalId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/discovery/unreleased/search': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          q?: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/events': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'text/event-stream': string;
          };
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/library/albums': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          limit?: number;
          offset?: number;
          q?: string;
          sort?: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/library/artists': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          limit?: number;
          offset?: number;
          q?: string;
          sort?: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/playback/queue-state': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['QueueStateResponse'];
          };
        };
        '429': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.rate_limited';
            };
          };
        };
        '500': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'internal';
            };
          };
        };
        '503': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.unavailable';
            };
          };
        };
      };
    };
    put: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['SaveQueueRequest'];
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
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
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
            };
          };
        };
        '413': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'request.too_large';
            };
          };
        };
        '429': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.rate_limited';
            };
          };
        };
        '500': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'internal';
            };
          };
        };
        '503': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.unavailable';
            };
          };
        };
      };
    };
    post?: never;
    delete: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
        '500': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'internal';
            };
          };
        };
        '503': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.unavailable';
            };
          };
        };
      };
    };
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/playback/queue-state/position': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody: {
        content: {
          'application/json': components['schemas']['SaveQueuePositionRequest'];
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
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
        '409': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
            };
          };
        };
        '413': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'request.too_large';
            };
          };
        };
        '429': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.rate_limited';
            };
          };
        };
        '500': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'internal';
            };
          };
        };
        '503': {
          headers: Record<string, unknown>;
          content: {
            'application/problem+json': components['schemas']['Problem'] & {
              code?: 'playback.unavailable';
            };
          };
        };
      };
    };
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/playlists': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
        '201': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/playlists/{playlistId}': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    options?: never;
    head?: never;
    patch: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    trace?: never;
  };
  '/v1/playlists/{playlistId}/tracks': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/playlists/{playlistId}/tracks/batch': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/playlists/{playlistId}/tracks/reorder': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    trace?: never;
  };
  '/v1/playlists/{playlistId}/tracks/{trackId}': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post?: never;
    delete: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          playlistId: string;
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/public/auth-failures': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/telemetry/events': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          limit?: number;
          offset?: number;
          q?: string;
          sort?: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
        '201': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/featured-backfill': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: {
          limit?: number;
          offset?: number;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/featuring': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: {
          deezer_id?: number;
          mbid?: string;
          name?: string;
        };
        header?: never;
        path?: never;
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/{trackId}': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post?: never;
    delete: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/{trackId}/audio': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'audio/*': string;
          };
        };
        '206': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/{trackId}/audio/recover': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '202': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/{trackId}/reacquire': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '202': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/{trackId}/retry': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '202': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/{trackId}/status': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
  '/v1/tracks/{trackId}/track-number': {
    parameters: {
      query?: never;
      header?: never;
      path?: never;
      cookie?: never;
    };
    get?: never;
    put?: never;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch: {
      parameters: {
        query?: never;
        header?: never;
        path: {
          trackId: string;
        };
        cookie?: never;
      };
      requestBody?: never;
      responses: {
        '204': {
          headers: Record<string, unknown>;
          content?: never;
        };
      };
    };
    trace?: never;
  };
}
export interface components {
  schemas: {
    CurrentTrackResponse: {
      acquisition_status: string;
      artist: string;
      artwork_url: null | string;
      duration_seconds: null | number;
      id: string;
      title: string;
    };
    Problem: {
      code:
        | 'internal'
        | 'request.invalid_id'
        | 'request.invalid_body'
        | 'request.too_large'
        | 'request.timeout'
        | 'auth.throttled'
        | 'auth.unavailable'
        | 'auth.token_invalid'
        | 'auth.token_missing'
        | 'auth.token_malformed'
        | 'auth.token_signature_invalid'
        | 'auth.token_expired'
        | 'auth.token_revoked'
        | 'auth.token_claim_missing_exp'
        | 'auth.token_claim_invalid_iss'
        | 'auth.token_claim_invalid_aud'
        | 'auth.token_claim_invalid_sub'
        | 'auth.token_claim_invalid_iat'
        | 'auth_failure.invalid_body'
        | 'eventstream.streaming_unsupported'
        | 'eventstream.too_many_streams'
        | 'observe.principal_required'
        | 'observe.invalid_group_by'
        | 'observe.invalid_window_days'
        | 'observe.discography_quality_timeout'
        | 'observe.event_feed_unavailable'
        | 'observe.stream_subscriber_limit'
        | 'observe.streaming_unsupported'
        | 'observe.stream_unavailable'
        | 'catalog.track_not_found'
        | 'catalog.playlist_not_found'
        | 'catalog.audio_not_available'
        | 'catalog.audio_temporarily_unavailable'
        | 'catalog.temporarily_unavailable'
        | 'catalog.audio_orphaned'
        | 'catalog.track_already_in_playlist'
        | 'catalog.track_ids_required'
        | 'catalog.batch_too_large'
        | 'catalog.invalid_track_id'
        | 'catalog.featured_artist_key_required'
        | 'catalog.invalid_deezer_id'
        | 'catalog.playlist_full'
        | 'catalog.too_many_playlists'
        | 'catalog.library_full'
        | 'catalog.backfill_cooling_down'
        | 'catalog.backfill_in_progress'
        | 'catalog.audio_rate_limited'
        | 'catalog.write_rate_limited'
        | 'catalog.validation_error'
        | 'discovery.rate_limited'
        | 'discovery.invalid_favorite'
        | 'discovery.favorites_full'
        | 'discovery.invalid_event'
        | 'discovery.invalid_body'
        | 'discovery.invalid_event_type'
        | 'discovery.invalid_kind'
        | 'discovery.invalid_param'
        | 'discovery.invalid_provider'
        | 'discovery.q_required'
        | 'discovery.all_providers_failed'
        | 'discovery.content_unserved'
        | 'discovery.provider_timeout'
        | 'discovery.provider_rate_limited'
        | 'discovery.provider_circuit_open'
        | 'enrichment_unavailable'
        | 'discovery.provider_error'
        | 'playback.rate_limited'
        | 'playback.unavailable'
        | 'playback.stale_queue_write'
        | 'playback.queue_position_mismatch'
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
        | 'playback.natural_order_mismatch'
        | 'acquisition.retry_not_failed'
        | 'acquisition.cooldown_active'
        | 'acquisition.reacquire_not_ready'
        | 'acquisition.job_in_flight'
        | 'acquisition.shutting_down'
        | 'acquisition.paused';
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
  };
  responses: never;
  parameters: never;
  requestBodies: never;
  headers: never;
  pathItems: never;
}
