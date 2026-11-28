import { ApiError } from '@shared/failure';
import type {
  ResolvedAudioUrl,
  LyricsResponse,
  QueueSourceRequestWire,
  QueueSourceWire,
  QueueStateResponse,
  SaveQueueStateRequest,
} from '@shared/apiClient';
import type { TrackResponse } from '@shared/catalog';
import type { PlaybackPort } from '@features/player';

const MAX_ALL_TRACKS = 10_000;
const NOT_FOUND_STATUS = 404;
const MEMORY_API_BASE = 'https://memory.test';

export interface MemoryPlaybackSeed {
  audioUrls?: Record<string, { url: string; version: string }>;
  tracks?: TrackResponse[];
  lyrics?: Record<string, LyricsResponse>;
  queueState?: QueueStateResponse;
}

function sourceAsServed(source: QueueSourceRequestWire | null): QueueSourceWire | null {
  if (source === null) return null;
  switch (source.kind) {
    case 'library':
      return { kind: 'library' };
    case 'playlist': {
      const playlist = { kind: 'playlist', playlist_id: source.playlist_id ?? '' } as const;
      return source.name === undefined ? playlist : { ...playlist, name: source.name };
    }
    case 'search': {
      const search = { kind: 'search' } as const;
      return source.query === undefined ? search : { ...search, query: source.query };
    }
    default: {
      const unrecognized: never = source.kind;
      return unrecognized;
    }
  }
}

export function queueStateAsServed(body: SaveQueueStateRequest): QueueStateResponse {
  return { ...body, source: sourceAsServed(body.source) };
}

function notFound(what: string): ApiError {
  return new ApiError(NOT_FOUND_STATUS, `${what} not found`);
}

export function createMemoryPlaybackPort(seed: MemoryPlaybackSeed = {}): PlaybackPort {
  const audioUrls = seed.audioUrls ?? {};
  const tracks = [...(seed.tracks ?? [])];
  const lyrics = seed.lyrics ?? {};
  let queueState = seed.queueState;

  return {
    audioStreamUrl: (trackId) => `${MEMORY_API_BASE}/v1/tracks/${trackId}/audio`,
    audioRequestHeaders: async () => ({}),
    recoverAudio: async (trackId) => {
      await Promise.resolve();
      if (audioUrls[trackId] === undefined) throw notFound(`track ${trackId}`);
    },
    fetchAudioUrls: async (trackIds) => {
      if (trackIds.length === 0) return [];
      await Promise.resolve();
      return trackIds.flatMap((trackId): ResolvedAudioUrl[] => {
        const found = audioUrls[trackId];
        return found === undefined ? [] : [{ trackId, ...found }];
      });
    },
    getQueueState: async () => {
      await Promise.resolve();
      if (queueState === undefined) throw notFound('queue state');
      return queueState;
    },
    saveQueueState: async (body) => {
      await Promise.resolve();
      queueState = queueStateAsServed(body);
    },
    getLyrics: async ({ title }) => {
      await Promise.resolve();
      const found = lyrics[title];
      if (found === undefined) throw notFound(`lyrics for ${title}`);
      return found;
    },
    getAllTracks: async () => {
      await Promise.resolve();
      return {
        items: tracks.slice(0, MAX_ALL_TRACKS),
        truncated: tracks.length > MAX_ALL_TRACKS,
      };
    },
  };
}
