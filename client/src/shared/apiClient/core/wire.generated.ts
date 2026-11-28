import type { ApiErrorCode } from '@shared/failure';
export interface paths {
  '/v1/audio-urls': {
    post: SharedShape1;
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
  '/v1/discovery/artists/{provider}/{externalId}/albums': SharedShape2;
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
  '/v1/discovery/artists/{provider}/{externalId}/top-tracks': SharedShape2;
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
  '/v1/discovery/enrichment/deezer': SharedShape3;
  '/v1/discovery/events': SharedShape4;
  '/v1/discovery/favorites': {
    get: SharedShape1;
    put: SharedShape1;
    delete: SharedShape5;
  };
  '/v1/discovery/lyrics': SharedShape3;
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
    post: SharedShape5;
    delete: SharedShape5;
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
  '/v1/library/albums': SharedShape6;
  '/v1/library/artists': SharedShape6;
  '/v1/playback/queue-state': {
    get: {
      responses: {
        '200': {
          headers: Record<string, unknown>;
          content: {
            'application/json': components['schemas']['QueueStateResponse'];
          };
        };
        '429': SharedShape8;
        '500': SharedShape9;
        '503': SharedShape10;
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
        '409': SharedShape11;
        '413': SharedShape12;
        '429': SharedShape8;
        '500': SharedShape9;
        '503': SharedShape10;
      };
    };
    delete: {
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
        '500': SharedShape9;
        '503': SharedShape10;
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
        '409': SharedShape11;
        '413': SharedShape12;
        '429': SharedShape8;
        '500': SharedShape9;
        '503': SharedShape10;
      };
    };
  };
  '/v1/playlists': {
    get: SharedShape1;
    post: SharedShape13;
  };
  '/v1/playlists/{playlistId}': {
    get: SharedShape14;
    delete: SharedShape15;
    patch: SharedShape14;
  };
  '/v1/playlists/{playlistId}/tracks': {
    post: SharedShape15;
    delete: SharedShape14;
  };
  '/v1/playlists/{playlistId}/tracks/batch': {
    post: SharedShape14;
  };
  '/v1/playlists/{playlistId}/tracks/reorder': {
    patch: SharedShape15;
  };
  '/v1/playlists/{playlistId}/tracks/{trackId}': {
    delete: {
      parameters: {
        path: {
          playlistId: string;
          trackId: string;
        };
      };
      responses: {
        '204': {
          headers: Record<string, unknown>;
        };
      };
    };
  };
  '/v1/public/auth-failures': SharedShape4;
  '/v1/telemetry/events': SharedShape4;
  '/v1/tracks': {
    get: SharedShape7;
    post: SharedShape13;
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
        };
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
        };
      };
    };
  };
  '/v1/tracks/{trackId}': {
    delete: SharedShape16;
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
      };
    };
  };
  '/v1/tracks/{trackId}/audio/recover': SharedShape17;
  '/v1/tracks/{trackId}/reacquire': SharedShape17;
  '/v1/tracks/{trackId}/retry': SharedShape17;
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
        };
      };
    };
  };
  '/v1/tracks/{trackId}/track-number': {
    patch: SharedShape16;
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
type SharedShape1 = {
  responses: {
    '200': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape2 = {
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
type SharedShape3 = {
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
type SharedShape5 = {
  responses: {
    '204': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape4 = {
  post: SharedShape5;
};
type SharedShape7 = {
  parameters: {
    query?: {
      limit?: number;
      offset?: number;
      q?: string;
      sort?: string;
    };
  };
  responses: {
    '200': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape6 = {
  get: SharedShape7;
};
type SharedShape8 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.rate_limited';
    };
  };
};
type SharedShape9 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'internal';
    };
  };
};
type SharedShape10 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.unavailable';
    };
  };
};
type SharedShape11 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'playback.stale_queue_write' | 'playback.queue_position_mismatch';
    };
  };
};
type SharedShape12 = {
  headers: Record<string, unknown>;
  content: {
    'application/problem+json': components['schemas']['Problem'] & {
      code?: 'request.too_large';
    };
  };
};
type SharedShape13 = {
  responses: {
    '200': {
      headers: Record<string, unknown>;
    };
    '201': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape14 = {
  parameters: {
    path: {
      playlistId: string;
    };
  };
  responses: {
    '200': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape15 = {
  parameters: {
    path: {
      playlistId: string;
    };
  };
  responses: {
    '204': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape16 = {
  parameters: {
    path: {
      trackId: string;
    };
  };
  responses: {
    '204': {
      headers: Record<string, unknown>;
    };
  };
};
type SharedShape17 = {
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
